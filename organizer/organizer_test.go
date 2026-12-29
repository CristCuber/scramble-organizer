package organizer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/yeka/zip"
)

// ---- pure helpers ----

func TestParseActivityCode(t *testing.T) {
	tests := []struct {
		code      string
		wantEvent string
		wantParts map[byte]int
		wantErr   bool
	}{
		{"333-r1", "333", map[byte]int{'r': 1}, false},
		{"333-r1-g2", "333", map[byte]int{'r': 1, 'g': 2}, false},
		{"333fm-r2-a3", "333fm", map[byte]int{'r': 2, 'a': 3}, false},
		{"333-g1", "", nil, true},  // no round
		{"333", "", nil, true},     // no round
		{"333-r", "", nil, true},   // part too short
		{"333-rx", "", nil, true},  // not a number
		{"333-r1-", "", nil, true}, // empty part
	}
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			event, parts, err := parseActivityCode(tt.code)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if event != tt.wantEvent {
				t.Errorf("event = %q, want %q", event, tt.wantEvent)
			}
			if !reflect.DeepEqual(parts, tt.wantParts) {
				t.Errorf("parts = %v, want %v", parts, tt.wantParts)
			}
		})
	}
}

func TestGetAlphabetFromOrder(t *testing.T) {
	tests := map[int]string{1: "A", 2: "B", 26: "Z", 0: "", 27: "", -1: ""}
	for in, want := range tests {
		if got := getAlphabetFromOrder(in); got != want {
			t.Errorf("getAlphabetFromOrder(%d) = %q, want %q", in, got, want)
		}
	}
}

func TestSafeFolderName(t *testing.T) {
	tests := []struct{ name, want string }{
		{"Main Room", "Main Room"},
		{"ห้องประชุม 1", "ห้องประชุม 1"},
		{"Hall A/B", "Hall A-B"},
		{`Floor 2: "Blue" \ <x>|y?*`, "Floor 2- -Blue- - -x--y--"},
		{"Mall Co., Ltd. ", "Mall Co., Ltd"},
		{"..", "_"},
		{"", "_"},
	}
	for _, tt := range tests {
		if got := safeFolderName(tt.name); got != tt.want {
			t.Errorf("safeFolderName(%q) = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestEventDetailFolderNameAndSets(t *testing.T) {
	groups := EventDetail{EventCode: "333", EventName: "3x3x3", EventRound: 2, EventGroups: []string{"A", "B"}}
	if got := groups.folderName(); got != "3x3x3_r2" {
		t.Errorf("folderName = %q", got)
	}
	wantSets := []scrambleSet{
		{name: "3x3x3 Round 2 Scramble Set A", label: "3x3x3 Round 2 Set A"},
		{name: "3x3x3 Round 2 Scramble Set B", label: "3x3x3 Round 2 Set B"},
	}
	if got := groups.scrambleSets(); !reflect.DeepEqual(got, wantSets) {
		t.Errorf("scrambleSets = %+v, want %+v", got, wantSets)
	}

	for _, code := range []string{"333fm", "333mbf"} {
		name := EventCodeToFullMap[code]
		attempt := EventDetail{EventCode: code, EventName: name, EventRound: 1, EventAttempt: 3, EventGroups: []string{"A", "B"}}
		if !attempt.isAttemptBased() {
			t.Errorf("%s should be attempt based", code)
		}
		if got, want := attempt.folderName(), name+"_r1_a3"; got != want {
			t.Errorf("folderName = %q, want %q", got, want)
		}
		want := []scrambleSet{{
			name:  name + " Round 1 Scramble Set A Attempt 3",
			label: name + " Round 1 Attempt 3",
		}}
		if got := attempt.scrambleSets(); !reflect.DeepEqual(got, want) {
			t.Errorf("scrambleSets = %+v, want %+v", got, want)
		}
	}

	empty := EventDetail{EventCode: "222", EventName: "2x2x2", EventRound: 1}
	if got := empty.scrambleSets(); len(got) != 0 {
		t.Errorf("no groups should give no sets, got %+v", got)
	}
}

// ---- schedule ----

func TestBuildEventDetails(t *testing.T) {
	events, err := buildEventDetails(testCompetition())
	if err != nil {
		t.Fatal(err)
	}

	type row struct {
		code, start string
		round       int
		attempt     int
		groups      []string
	}
	var got []row
	for _, e := range events {
		got = append(got, row{e.EventCode, e.EventStartTime.Format("2006-01-02 15:04 MST"), e.EventRound, e.EventAttempt, e.EventGroups})
		if e.EventVenue != "Main Venue" || e.EventRoom != "Main Room" {
			t.Errorf("venue/room = %q/%q", e.EventVenue, e.EventRoom)
		}
	}
	want := []row{
		{"222", "2026-03-01 08:00 +07", 1, 0, []string{"A"}},
		{"333", "2026-03-01 09:00 +07", 1, 0, []string{"A", "B"}},
		// 18:00 UTC is already the next day in Bangkok.
		{"333fm", "2026-03-02 01:00 +07", 1, 1, nil},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("events =\n%+v\nwant\n%+v", got, want)
	}
	if events[0].EventName != "2x2x2" || events[2].EventName != "3x3x3 Fewest Moves" {
		t.Errorf("event names = %q, %q", events[0].EventName, events[2].EventName)
	}
}

func TestBuildEventDetailsStableForSameStart(t *testing.T) {
	start := time.Date(2026, 3, 1, 2, 0, 0, 0, time.UTC)
	comp := WCACompetition{Schedule: Schedule{Venues: []Venue{{
		VenueName: "V", Timezone: "UTC",
		Rooms: []Room{
			{RoomName: "Red", Activities: []Activity{{ActivityCode: "pyram-r1", StartTime: start}}},
			{RoomName: "Blue", Activities: []Activity{{ActivityCode: "skewb-r1", StartTime: start}}},
		},
	}}}}
	events, err := buildEventDetails(comp)
	if err != nil {
		t.Fatal(err)
	}
	if events[0].EventRoom != "Red" || events[1].EventRoom != "Blue" {
		t.Errorf("equal start times should keep schedule order, got %s, %s", events[0].EventRoom, events[1].EventRoom)
	}
}

func TestBuildEventDetailsErrors(t *testing.T) {
	badTZ := testCompetition()
	badTZ.Schedule.Venues[0].Timezone = "Not/AZone"
	if _, err := buildEventDetails(badTZ); err == nil || !strings.Contains(err.Error(), "invalid timezone") {
		t.Errorf("bad timezone: err = %v", err)
	}

	badCode := testCompetition()
	badCode.Schedule.Venues[0].Rooms[0].Activities[0].ActivityCode = "333-gx"
	if _, err := buildEventDetails(badCode); err == nil {
		t.Error("bad activity code: want error")
	}

	badChild := testCompetition()
	badChild.Schedule.Venues[0].Rooms[0].Activities[0].ChildActivities[0].ActivityCode = "333-r1-gx"
	if _, err := buildEventDetails(badChild); err == nil {
		t.Error("bad child activity code: want error")
	}
}

// ---- passcodes ----

func TestReadPasscodes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "codes.txt")
	content := "Header line without colon\n" +
		"3x3x3 Round 1 Scramble Set A: abc123\n" +
		"  2x2x2 Round 1 Scramble Set A :  xyz  \n" +
		"\n" +
		"Weird: has: colons\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := readPasscodes(path)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"3x3x3 Round 1 Scramble Set A": "abc123",
		"2x2x2 Round 1 Scramble Set A": "xyz",
		"Weird":                        "has: colons",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("passcodes = %v, want %v", got, want)
	}

	if _, err := readPasscodes(filepath.Join(t.TempDir(), "missing.txt")); err == nil {
		t.Error("missing file: want error")
	}
}

// ---- zip handling ----

func TestIsZipEncrypted(t *testing.T) {
	dir := t.TempDir()
	plain := writeZip(t, filepath.Join(dir, "plain.zip"), "", map[string][]byte{"a.txt": []byte("a")})
	secret := writeZip(t, filepath.Join(dir, "secret.zip"), "pw", map[string][]byte{"a.txt": []byte("a")})

	if enc, err := isZipEncrypted(plain); err != nil || enc {
		t.Errorf("plain: enc=%v err=%v", enc, err)
	}
	if enc, err := isZipEncrypted(secret); err != nil || !enc {
		t.Errorf("secret: enc=%v err=%v", enc, err)
	}
	if _, err := isZipEncrypted(filepath.Join(dir, "missing.zip")); err == nil {
		t.Error("missing zip: want error")
	}
}

func TestExtractFiles(t *testing.T) {
	dir := t.TempDir()
	files := map[string][]byte{
		"nested/folder/wanted.txt": []byte("hello"),
		"other.txt":                []byte("skip me"),
	}
	plain := writeZip(t, filepath.Join(dir, "plain.zip"), "", files)
	secret := writeZip(t, filepath.Join(dir, "secret.zip"), "pw", files)

	t.Run("plain, flattens path", func(t *testing.T) {
		dest := t.TempDir()
		if err := extractFiles(plain, dest, "", "wanted.txt"); err != nil {
			t.Fatal(err)
		}
		assertFile(t, filepath.Join(dest, "wanted.txt"), "hello")
		if _, err := os.Stat(filepath.Join(dest, "other.txt")); !os.IsNotExist(err) {
			t.Error("unrequested file was extracted")
		}
	})

	t.Run("encrypted, right password", func(t *testing.T) {
		dest := t.TempDir()
		if err := extractFiles(secret, dest, "pw", "wanted.txt"); err != nil {
			t.Fatal(err)
		}
		assertFile(t, filepath.Join(dest, "wanted.txt"), "hello")
	})

	t.Run("encrypted, wrong password", func(t *testing.T) {
		// Each password garbles the data in its own way, so one is not enough.
		for i := 0; i < 100; i++ {
			password := fmt.Sprint("nope", i)
			err := extractFiles(secret, t.TempDir(), password, "wanted.txt")
			if !errors.Is(err, ErrWrongPassword) {
				t.Errorf("password %q: err = %v, want ErrWrongPassword", password, err)
			}
		}
	})

	t.Run("missing entry", func(t *testing.T) {
		err := extractFiles(plain, t.TempDir(), "", "wanted.txt", "absent.txt")
		if !errors.Is(err, ErrZipMismatch) || !strings.Contains(err.Error(), "absent.txt") {
			t.Errorf("err = %v, want ErrZipMismatch naming absent.txt", err)
		}
	})
}

func TestExtractAllFlattensAndBlocksTraversal(t *testing.T) {
	dir := t.TempDir()
	zipPath := writeZip(t, filepath.Join(dir, "in.zip"), "", map[string][]byte{
		"sub/a.pdf":  []byte("A"),
		"b.pdf":      []byte("B"),
		"../evil.sh": []byte("X"),
	})
	dest := filepath.Join(dir, "out", "dest")
	if err := extractAll(zipPath, dest); err != nil {
		t.Fatal(err)
	}
	assertFile(t, filepath.Join(dest, "a.pdf"), "A")
	assertFile(t, filepath.Join(dest, "b.pdf"), "B")
	assertFile(t, filepath.Join(dest, "evil.sh"), "X")
	if _, err := os.Stat(filepath.Join(dir, "out", "evil.sh")); !os.IsNotExist(err) {
		t.Error("entry escaped destDir")
	}
}

// ---- WCIF ----

func TestGetWCIF(t *testing.T) {
	t.Run("ok", func(t *testing.T) {
		var gotPath string
		fakeWCA(t, func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.EscapedPath()
			json.NewEncoder(w).Encode(testCompetition())
		})
		comp, err := getWCIF("Test Open/2026")
		if err != nil {
			t.Fatal(err)
		}
		if comp.CompetitionName != "Test Open 2026" || len(comp.Schedule.Venues) != 1 {
			t.Errorf("competition = %+v", comp)
		}
		if want := "/api/v0/competitions/Test%20Open%2F2026/wcif/version/2"; gotPath != want {
			t.Errorf("path = %q, want %q (id must be escaped)", gotPath, want)
		}
	})

	t.Run("not found", func(t *testing.T) {
		fakeWCA(t, func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) })
		if _, err := getWCIF("Nope"); !errors.Is(err, ErrCompetitionNotFound) {
			t.Errorf("err = %v, want ErrCompetitionNotFound", err)
		}
	})

	t.Run("server error", func(t *testing.T) {
		fakeWCA(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusBadGateway) })
		_, err := getWCIF("X")
		if err == nil || errors.Is(err, ErrCompetitionNotFound) || !strings.Contains(err.Error(), "502") {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("bad json", func(t *testing.T) {
		fakeWCA(t, func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("{not json")) })
		if _, err := getWCIF("X"); err == nil || !strings.Contains(err.Error(), "decoding WCIF") {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("no answer in time", func(t *testing.T) {
		setWCATimeout(t, 50*time.Millisecond)
		fakeWCA(t, func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
		if _, err := getWCIF("X"); !errors.Is(err, ErrWCAUnreachable) {
			t.Errorf("err = %v, want ErrWCAUnreachable", err)
		}
	})

	t.Run("reply stops halfway", func(t *testing.T) {
		setWCATimeout(t, 200*time.Millisecond)
		fakeWCA(t, func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte(`{"name":`))
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		})
		if _, err := getWCIF("X"); !errors.Is(err, ErrWCAUnreachable) {
			t.Errorf("err = %v, want ErrWCAUnreachable", err)
		}
	})
}

func setWCATimeout(t *testing.T, d time.Duration) {
	t.Helper()
	orig := wcaClient.Timeout
	wcaClient.Timeout = d
	t.Cleanup(func() { wcaClient.Timeout = orig })
}

// ---- Run end to end ----

func TestRun(t *testing.T) {
	serveCompetition(t, testCompetition())
	dir := t.TempDir()
	zipPath := writeScrambleZip(t, filepath.Join(dir, "in.zip"), "Test Open 2026", "")
	outDir := filepath.Join(dir, "scramble")

	result, err := Run(Options{CompetitionID: "TestOpen2026", ZipPath: zipPath, OutDir: outDir})
	if err != nil {
		t.Fatal(err)
	}

	if result.CompetitionName != "Test Open 2026" || result.OutDir != outDir {
		t.Errorf("result = %+v", result)
	}

	wantEvents := []EventResult{
		{Order: 1, Date: "2026-03-01", Venue: "Main Venue", Room: "Main Room", Event: "2x2x2", Round: 1, Folder: "01_2x2x2_r1",
			Sets: []string{"2x2x2 Round 1 Scramble Set A"}},
		{Order: 2, Date: "2026-03-01", Venue: "Main Venue", Room: "Main Room", Event: "3x3x3", Round: 1, Folder: "02_3x3x3_r1",
			Sets: []string{"3x3x3 Round 1 Scramble Set A", "3x3x3 Round 1 Scramble Set B"}},
		{Order: 3, Date: "2026-03-02", Venue: "Main Venue", Room: "Main Room", Event: "3x3x3 Fewest Moves", Round: 1, Attempt: 1, Folder: "03_3x3x3 Fewest Moves_r1_a1",
			Sets: []string{"3x3x3 Fewest Moves Round 1 Scramble Set A Attempt 1"}},
	}
	if !reflect.DeepEqual(result.Events, wantEvents) {
		t.Errorf("events =\n%+v\nwant\n%+v", result.Events, wantEvents)
	}

	wantWarnings := []string{`no passcode found for "3x3x3 Fewest Moves Round 1 Scramble Set A Attempt 1", so this PDF cannot be opened until you find its passcode`}
	if !reflect.DeepEqual(result.Warnings, wantWarnings) {
		t.Errorf("warnings = %q, want %q", result.Warnings, wantWarnings)
	}

	for _, ev := range wantEvents {
		for _, set := range ev.Sets {
			assertFile(t, filepath.Join(outDir, ev.Room, ev.Date, ev.Folder, set+".pdf"), "pdf:"+set)
		}
	}

	// core.test.mjs in the scramble-desk.github.io repo reads a copy of this file. Update both when the format changes.
	assertFile(t, filepath.Join("testdata", "passcodes.txt"), result.Passcodes)

	// The passcodes must not be written next to the PDFs.
	filepath.WalkDir(outDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			t.Error(err)
		} else if !d.IsDir() && filepath.Ext(path) != ".pdf" {
			t.Errorf("unexpected file in the output: %s", path)
		}
		return nil
	})

	// The extracted secrets must not be left behind next to the output.
	leftovers, _ := filepath.Glob(filepath.Join(dir, "extracted_files_*"))
	if len(leftovers) != 0 {
		t.Errorf("temporary extract folder left behind: %v", leftovers)
	}
}

// TNoodle names its files after the short name, or after the name typed in it by hand.
func TestRunZipTitles(t *testing.T) {
	const name, shortName = "Mall's Test: Open 2026", "Test: Open 2026"
	tests := []struct {
		title string // in the zip's file names
		want  error
	}{
		{"Test Open 2026", nil},        // short name, without the ":"
		{"Mall's Test Open 2026", nil}, // full name, without the ":"
		{"Other Open 2026", ErrZipMismatch},
	}
	for _, tt := range tests {
		t.Run(tt.title, func(t *testing.T) {
			// Serve the WCA's own field names, so that a wrong JSON tag fails too.
			schedule, err := json.Marshal(testCompetition().Schedule)
			if err != nil {
				t.Fatal(err)
			}
			fakeWCA(t, func(w http.ResponseWriter, r *http.Request) {
				json.NewEncoder(w).Encode(map[string]any{"name": name, "shortName": shortName, "schedule": json.RawMessage(schedule)})
			})
			dir := t.TempDir()
			zipPath := writeScrambleZip(t, filepath.Join(dir, "in.zip"), tt.title, "")

			result, err := Run(Options{CompetitionID: "X", ZipPath: zipPath, OutDir: filepath.Join(dir, "out")})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if err == nil && (result.CompetitionName != name || len(result.Events) != 3) {
				t.Errorf("name = %q, %d events; want the full name and 3 events", result.CompetitionName, len(result.Events))
			}
		})
	}
}

func TestStripAccents(t *testing.T) {
	tests := map[string]string{
		"Café Open São 2026": "Cafe Open Sao 2026",
		"Cafe\u0301":         "Cafe", // the accent as a character of its own
		"Łódź Đà Nẵng":       "Lodz Da Nang",
		"Trøndelag Straße":   "Trøndelag Straße", // TNoodle keeps these
		"แข่งรูบิคที่กรุงเทพ 2026": "แข่งรูบิคที่กรุงเทพ 2026",
	}
	for in, want := range tests {
		if got := stripAccents(in); got != want {
			t.Errorf("stripAccents(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFindZipTitleAccents(t *testing.T) {
	comp := WCACompetition{CompetitionName: "Café: Open 2026"}
	for _, title := range []string{"Cafe Open 2026", "Café Open 2026"} {
		zipPath := writeScrambleZip(t, filepath.Join(t.TempDir(), "in.zip"), title, "")
		if got, err := findZipTitle(zipPath, comp); err != nil || got != title {
			t.Errorf("findZipTitle = %q, %v; want %q", got, err, title)
		}
	}
}

// Fewest Moves can run in two rooms at once, with the same scramble.
func TestRunAttemptInTwoRooms(t *testing.T) {
	comp := testCompetition()
	venue := &comp.Schedule.Venues[0]
	venue.Rooms = append(venue.Rooms, Room{RoomName: "Side Room", Activities: []Activity{venue.Rooms[0].Activities[2]}})
	serveCompetition(t, comp)
	dir := t.TempDir()
	zipPath := writeScrambleZip(t, filepath.Join(dir, "in.zip"), "Test Open 2026", "")
	outDir := filepath.Join(dir, "out")

	result, err := Run(Options{CompetitionID: "X", ZipPath: zipPath, OutDir: outDir})
	if err != nil {
		t.Fatal(err)
	}
	const set = "3x3x3 Fewest Moves Round 1 Scramble Set A Attempt 1"
	assertFile(t, filepath.Join(outDir, "Main Room", "2026-03-02", "03_3x3x3 Fewest Moves_r1_a1", set+".pdf"), "pdf:"+set)
	assertFile(t, filepath.Join(outDir, "Side Room", "2026-03-02", "04_3x3x3 Fewest Moves_r1_a1", set+".pdf"), "pdf:"+set)

	// The phone lists the attempt under both rooms.
	if n := strings.Count(result.Passcodes, "3x3x3 Fewest Moves Round 1 Attempt 1:"); n != 2 {
		t.Errorf("the attempt is %d times in the passcode list, want 2:\n%s", n, result.Passcodes)
	}
	want := `3x3x3 Fewest Moves Round 1 Attempt 1 is in the WCA schedule more than once, so the same PDF is also in folder "04_3x3x3 Fewest Moves_r1_a1"`
	if len(result.Warnings) != 2 || result.Warnings[1] != want { // the first one is about its missing passcode
		t.Errorf("warnings = %q, want the second to be %q", result.Warnings, want)
	}
}

// Two groups must never get the same scrambles, so a group that is scheduled twice stays an error.
func TestRunGroupInTwoRooms(t *testing.T) {
	comp := testCompetition()
	venue := &comp.Schedule.Venues[0]
	venue.Rooms = append(venue.Rooms, Room{RoomName: "Side Room", Activities: []Activity{venue.Rooms[0].Activities[0]}})
	serveCompetition(t, comp)
	dir := t.TempDir()
	zipPath := writeScrambleZip(t, filepath.Join(dir, "in.zip"), "Test Open 2026", "")
	if _, err := Run(Options{CompetitionID: "X", ZipPath: zipPath, OutDir: filepath.Join(dir, "out")}); err == nil {
		t.Error("a group in two rooms was accepted")
	}
}

func TestRunUnsafePlaceNames(t *testing.T) {
	comp := testCompetition()
	comp.Schedule.Venues[0].VenueName = "Mall: Floor 2"
	comp.Schedule.Venues[0].Rooms[0].RoomName = "Hall A/B"
	// Venue folders are only there with more than one venue. This one has a round without groups.
	comp.Schedule.Venues = append(comp.Schedule.Venues, Venue{VenueName: "Annex", Timezone: "Asia/Bangkok", Rooms: []Room{{
		RoomName: "Room 1", Activities: []Activity{{ActivityCode: "clock-r1", StartTime: time.Date(2026, 3, 1, 20, 0, 0, 0, time.UTC)}},
	}}})
	serveCompetition(t, comp)
	dir := t.TempDir()
	zipPath := writeScrambleZip(t, filepath.Join(dir, "in.zip"), "Test Open 2026", "")
	outDir := filepath.Join(dir, "out")

	result, err := Run(Options{CompetitionID: "TestOpen2026", ZipPath: zipPath, OutDir: outDir})
	if err != nil {
		t.Fatal(err)
	}
	assertFile(t, filepath.Join(outDir, "Mall- Floor 2", "Hall A-B", "2026-03-01", "01_2x2x2_r1", "2x2x2 Round 1 Scramble Set A.pdf"), "pdf:2x2x2 Round 1 Scramble Set A")
	if info, err := os.Stat(filepath.Join(outDir, "Annex", "Room 1", "2026-03-02", "04_Clock_r1")); err != nil || !info.IsDir() {
		t.Errorf("second venue's folder: %v", err)
	}
	// Only the folders change: the page still shows the real names.
	if ev := result.Events[0]; ev.Venue != "Mall: Floor 2" || ev.Room != "Hall A/B" {
		t.Errorf("venue, room = %q, %q", ev.Venue, ev.Room)
	}
}

func TestWriteOutputOrderWidth(t *testing.T) {
	events := make([]EventDetail, 100)
	for i := range events {
		events[i] = EventDetail{EventCode: "clock", EventName: "Clock", EventRound: 1}
	}
	var result Result
	if err := writeOutput(events, nil, t.TempDir(), t.TempDir(), &result); err != nil {
		t.Fatal(err)
	}
	if first, last := result.Events[0].Folder, result.Events[99].Folder; first != "001_Clock_r1" || last != "100_Clock_r1" {
		t.Errorf("folders = %q ... %q", first, last)
	}
}

func TestRunOutputNotEmpty(t *testing.T) {
	serveCompetition(t, testCompetition())
	dir := t.TempDir()
	opts := Options{
		CompetitionID: "TestOpen2026",
		ZipPath:       writeScrambleZip(t, filepath.Join(dir, "in.zip"), "Test Open 2026", ""),
		OutDir:        filepath.Join(dir, "out"),
	}

	// Finder leaves this file in any folder that it has shown.
	if err := os.MkdirAll(opts.OutDir, os.ModePerm); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(opts.OutDir, ".DS_Store"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Run(opts); err != nil {
		t.Fatalf("folder with only .DS_Store: %v", err)
	}

	if _, err := Run(opts); !errors.Is(err, ErrOutputNotEmpty) || !strings.Contains(err.Error(), opts.OutDir) {
		t.Errorf("second run: err = %v, want ErrOutputNotEmpty with the folder", err)
	}
	set := "2x2x2 Round 1 Scramble Set A"
	assertFile(t, filepath.Join(opts.OutDir, "Main Room", "2026-03-01", "01_2x2x2_r1", set+".pdf"), "pdf:"+set)
}

func TestRunLeftOutWarnings(t *testing.T) {
	// The fixture's FMC set has no passcode, so that warning always comes first.
	const activity333 = 0

	tests := []struct {
		name string
		edit func(rooms []Room) []Room
		want []string
	}{
		{"round without groups", func(rooms []Room) []Room {
			rooms[0].Activities[activity333].ChildActivities = nil
			return rooms
		}, []string{"3x3x3 Round 1 has no groups in the WCA schedule, so its folder is empty. Left out: Sets A, B"}},

		{"round without groups or PDFs", func(rooms []Room) []Room {
			rooms[0].Activities = append(rooms[0].Activities, Activity{ActivityCode: "clock-r1"})
			return rooms
		}, []string{"Clock Round 1 has no groups in the WCA schedule, so its folder is empty"}},

		{"more sets than groups", func(rooms []Room) []Room {
			act := &rooms[0].Activities[activity333]
			act.ChildActivities = act.ChildActivities[:1]
			return rooms
		}, []string{"3x3x3 Round 1 has scramble sets that match no group in the WCA schedule. Left out: Set B"}},

		{"round not in the schedule", func(rooms []Room) []Room {
			rooms[0].Activities = rooms[0].Activities[activity333+1:]
			return rooms
		}, []string{"3x3x3 Round 1 is not in the WCA schedule. Left out: Sets A, B"}},

		{"one room of a round without groups", func(rooms []Room) []Room {
			return append(rooms, Room{RoomName: "Side Room", Activities: []Activity{{ActivityCode: "333-r1"}}})
		}, []string{`3x3x3 Round 1 has no groups in room "Side Room" in the WCA schedule, so its folder there is empty`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			comp := testCompetition()
			comp.Schedule.Venues[0].Rooms = tt.edit(comp.Schedule.Venues[0].Rooms)
			serveCompetition(t, comp)
			dir := t.TempDir()
			zipPath := writeScrambleZip(t, filepath.Join(dir, "in.zip"), "Test Open 2026", "")

			result, err := Run(Options{CompetitionID: "TestOpen2026", ZipPath: zipPath, OutDir: filepath.Join(dir, "out")})
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Warnings) == 0 || !strings.HasPrefix(result.Warnings[0], "no passcode found") {
				t.Fatalf("warnings = %q", result.Warnings)
			}
			if got := result.Warnings[1:]; !reflect.DeepEqual(got, tt.want) {
				t.Errorf("warnings = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLeftOutWarningsAttemptsAndFileNames(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{
		"3x3x3 Fewest Moves Round 1 Scramble Set A Attempt 2.pdf",
		"3x3x3 Fewest Moves Round 1 Scramble Set B Attempt 1.pdf",
		"Something else.pdf",
		"notes.txt", // not a scramble PDF
	} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	events := []EventDetail{{EventCode: "333fm", EventName: "3x3x3 Fewest Moves", EventRound: 1, EventAttempt: 1}}

	got, err := leftOutWarnings(events, dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"3x3x3 Fewest Moves Round 1 has scramble sets that match no attempt in the WCA schedule. Left out: Sets A Attempt 2, B Attempt 1",
		"Something else is not in the WCA schedule",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("warnings = %q, want %q", got, want)
	}
}

func TestRunPasswordFlow(t *testing.T) {
	serveCompetition(t, testCompetition())
	dir := t.TempDir()
	zipPath := writeScrambleZip(t, filepath.Join(dir, "in.zip"), "Test Open 2026", "secret")

	opts := Options{CompetitionID: "TestOpen2026", ZipPath: zipPath, OutDir: filepath.Join(dir, "out")}
	if _, err := Run(opts); !errors.Is(err, ErrPasswordRequired) {
		t.Fatalf("no password: err = %v, want ErrPasswordRequired", err)
	}

	opts.Password = "wrong"
	if _, err := Run(opts); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("wrong password: err = %v, want ErrWrongPassword", err)
	}

	opts.Password = "secret"
	result, err := Run(opts)
	if err != nil {
		t.Fatalf("right password: %v", err)
	}
	if len(result.Events) != 3 {
		t.Errorf("got %d events, want 3", len(result.Events))
	}
}

func TestRunErrors(t *testing.T) {
	dir := t.TempDir()

	t.Run("zip missing", func(t *testing.T) {
		_, err := Run(Options{ZipPath: filepath.Join(dir, "missing.zip"), OutDir: filepath.Join(dir, "out")})
		if err == nil || !strings.Contains(err.Error(), "opening scramble zip") {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("zip of another competition", func(t *testing.T) {
		serveCompetition(t, testCompetition())
		zipPath := writeScrambleZip(t, filepath.Join(dir, "other.zip"), "Other Comp 2026", "")
		_, err := Run(Options{CompetitionID: "TestOpen2026", ZipPath: zipPath, OutDir: filepath.Join(dir, "out")})
		if !errors.Is(err, ErrZipMismatch) {
			t.Errorf("err = %v, want ErrZipMismatch", err)
		}
	})

	t.Run("PDF missing from display zip", func(t *testing.T) {
		comp := testCompetition()
		// Ask for a group C that the zip does not contain.
		act := &comp.Schedule.Venues[0].Rooms[0].Activities[0]
		act.ChildActivities = append(act.ChildActivities, Activity{ActivityCode: "333-r1-g3"})
		serveCompetition(t, comp)
		zipPath := writeScrambleZip(t, filepath.Join(dir, "short.zip"), "Test Open 2026", "")
		outDir := filepath.Join(dir, "out2")
		_, err := Run(Options{CompetitionID: "TestOpen2026", ZipPath: zipPath, OutDir: outDir})
		if err == nil || !strings.Contains(err.Error(), "3x3x3 Round 1 Scramble Set C.pdf") {
			t.Errorf("err = %v", err)
		}
		// Half a result would look complete, and would block the next run.
		if _, err := os.Stat(outDir); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("a failed run left the output folder behind (err = %v)", err)
		}
	})
}

func TestRunUnknownEvent(t *testing.T) {
	comp := testCompetition()
	room := &comp.Schedule.Venues[0].Rooms[0]
	room.Activities = append(room.Activities, Activity{ActivityCode: "newevent-r1", ActivityName: "New Event, Round 1"})
	serveCompetition(t, comp)
	dir := t.TempDir()
	zipPath := writeScrambleZip(t, filepath.Join(dir, "in.zip"), "Test Open 2026", "")
	_, err := Run(Options{CompetitionID: "X", ZipPath: zipPath, OutDir: filepath.Join(dir, "out")})
	if !errors.Is(err, ErrUnknownEvent) || !strings.Contains(err.Error(), "New Event, Round 1") {
		t.Errorf("err = %v, want ErrUnknownEvent naming the event", err)
	}
}

// FTO is a WCA event from January 2, 2027. TNoodle writes its name without a hyphen.
func TestRunFTO(t *testing.T) {
	const (
		name = "Test Open 2026"
		setA = "Face Turning Octahedron Round 1 Scramble Set A"
		setB = "Face Turning Octahedron Round 1 Scramble Set B"
	)
	comp := testCompetition()
	room := &comp.Schedule.Venues[0].Rooms[0]
	start := room.Activities[0].StartTime
	room.Activities = []Activity{{ActivityCode: "fto-r1", ActivityName: "Face Turning Octahedron, Round 1", StartTime: start, ChildActivities: []Activity{
		{ActivityCode: "fto-r1-g1", StartTime: start}, {ActivityCode: "fto-r1-g2", StartTime: start},
	}}}
	serveCompetition(t, comp)
	dir := t.TempDir()
	pdfs := zipBytes(t, "", map[string][]byte{"display/" + setA + ".pdf": []byte("a"), "display/" + setB + ".pdf": []byte("b")})
	zipPath := writeZip(t, filepath.Join(dir, "in.zip"), "", map[string][]byte{
		name + "/Printing/" + name + " - Computer Display PDFs.zip":                   pdfs,
		name + "/Printing/" + name + " - Computer Display PDF Passcodes - SECRET.txt": []byte(setA + ": pa\n" + setB + ": pb\n"),
		name + "/Interchange/" + name + ".json":                                       []byte("{}"),
	})
	outDir := filepath.Join(dir, "out")
	res, err := Run(Options{CompetitionID: "X", ZipPath: zipPath, OutDir: outDir})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("warnings = %v", res.Warnings)
	}
	if want := "Face Turning Octahedron Round 1 Set A: pa\nFace Turning Octahedron Round 1 Set B: pb\n"; !strings.Contains(res.Passcodes, want) {
		t.Errorf("passcodes = %q, want them to have %q", res.Passcodes, want)
	}
	for _, set := range []string{setA, setB} {
		found, _ := filepath.Glob(filepath.Join(outDir, "*", "*", "01_Face Turning Octahedron_r1", set+".pdf"))
		if len(found) != 1 {
			t.Errorf("%s.pdf is in %v, want it once in the folder of round 1", set, found)
		}
	}
}

// ---- fixtures ----

// testCompetition is one Bangkok venue: 222 r1 (1 group), 333 r1 (2 groups),
// a lunch break, and FMC attempt 1 that falls on the next local day.
func testCompetition() WCACompetition {
	utc := func(h int) time.Time { return time.Date(2026, 3, 1, h, 0, 0, 0, time.UTC) }
	return WCACompetition{
		CompetitionName: "Test Open 2026",
		Schedule: Schedule{
			StartDate:    "2026-03-01",
			NumberOfDays: 2,
			Venues: []Venue{{
				VenueID: 1, VenueName: "Main Venue", Timezone: "Asia/Bangkok",
				Rooms: []Room{{
					RoomID: 1, RoomName: "Main Room",
					Activities: []Activity{
						{ActivityCode: "333-r1", StartTime: utc(2), ChildActivities: []Activity{
							{ActivityCode: "333-r1-g1"}, {ActivityCode: "333-r1-g2"},
						}},
						{ActivityCode: "other-lunch", StartTime: utc(5)},
						{ActivityCode: "333fm-r1-a1", StartTime: utc(18), ChildActivities: []Activity{
							{ActivityCode: "333fm-r1-a1-g1"},
						}},
						{ActivityCode: "222-r1", StartTime: utc(1), ChildActivities: []Activity{
							{ActivityCode: "222-r1-g1"},
						}},
					},
				}},
			}},
		},
	}
}

// writeScrambleZip builds a TNoodle-like zip for testCompetition's events.
// The FMC set deliberately has no passcode.
func writeScrambleZip(t *testing.T, path, competitionName, password string) string {
	t.Helper()
	sets := []string{
		"2x2x2 Round 1 Scramble Set A",
		"3x3x3 Round 1 Scramble Set A",
		"3x3x3 Round 1 Scramble Set B",
		"3x3x3 Fewest Moves Round 1 Scramble Set A Attempt 1",
	}
	pdfs := map[string][]byte{}
	for _, s := range sets {
		pdfs["display/"+s+".pdf"] = []byte("pdf:" + s)
	}
	display := zipBytes(t, "", pdfs)

	passcodes := "Passcodes for " + competitionName + "\n" +
		"2x2x2 Round 1 Scramble Set A: p222a\n" +
		"3x3x3 Round 1 Scramble Set A: p333a\n" +
		"3x3x3 Round 1 Scramble Set B: p333b\n"

	return writeZip(t, path, password, map[string][]byte{
		competitionName + "/Printing/" + competitionName + " - Computer Display PDFs.zip":                   display,
		competitionName + "/Printing/" + competitionName + " - Computer Display PDF Passcodes - SECRET.txt": []byte(passcodes),
		competitionName + "/Interchange/" + competitionName + ".json":                                       []byte("{}"),
	})
}

func writeZip(t *testing.T, path, password string, files map[string][]byte) string {
	t.Helper()
	if err := os.WriteFile(path, zipBytes(t, password, files), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func zipBytes(t *testing.T, password string, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range files {
		var w interface{ Write([]byte) (int, error) }
		var err error
		if password != "" {
			// TNoodle's own method. A wrong password then shows up as garbled data, not as an error of its own.
			w, err = zw.Encrypt(name, password, zip.StandardEncryption)
		} else {
			w, err = zw.Create(name)
		}
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func assertFile(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Errorf("reading %s: %v", path, err)
		return
	}
	if string(got) != want {
		t.Errorf("%s =\n%q\nwant\n%q", path, got, want)
	}
}

// fakeWCA sends every outgoing HTTP request of http.DefaultTransport to handler for the test's duration.
func fakeWCA(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)

	orig := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		r = r.Clone(r.Context())
		r.URL.Scheme = "http"
		r.URL.Host = strings.TrimPrefix(srv.URL, "http://")
		return orig.RoundTrip(r)
	})
	t.Cleanup(func() { http.DefaultTransport = orig })
}

func serveCompetition(t *testing.T, comp WCACompetition) {
	t.Helper()
	fakeWCA(t, func(w http.ResponseWriter, r *http.Request) { json.NewEncoder(w).Encode(comp) })
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
