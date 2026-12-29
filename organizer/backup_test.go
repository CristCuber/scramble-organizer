package organizer

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseBackupSet(t *testing.T) {
	tests := []struct {
		name  string
		want  backupSet
		short string
	}{
		{"3x3x3 Round 2 Scramble Set B", backupSet{event: "3x3x3", round: 2, letter: "B"}, "Set B"},
		{"3x3x3 Multiple Blindfolded Round 1 Scramble Set AA Attempt 3",
			backupSet{event: "3x3x3 Multiple Blindfolded", round: 1, letter: "AA", attempt: 3}, "Set AA Attempt 3"},
	}
	for _, tt := range tests {
		tt.want.name = tt.name
		got, ok := parseBackupSet(tt.name)
		if !ok || got != tt.want || got.shortName() != tt.short {
			t.Errorf("parseBackupSet(%q) = %+v, %v, short name %q", tt.name, got, ok, got.shortName())
		}
	}
	for _, name := range []string{"", "notes", "3x3x3 Scramble Set A", "3x3x3 Round 1 Scramble Set A (1)"} {
		if _, ok := parseBackupSet(name); ok {
			t.Errorf("parseBackupSet(%q) should fail", name)
		}
	}
}

func TestBackupSetOrder(t *testing.T) {
	inOrder := []string{
		"3x3x3 Round 1 Scramble Set A Attempt 2", "3x3x3 Round 1 Scramble Set A Attempt 10", "3x3x3 Round 1 Scramble Set Z",
		"3x3x3 Round 1 Scramble Set AA", "3x3x3 Round 2 Scramble Set A", "3x3x3 Round 10 Scramble Set A",
	}
	for i := 1; i < len(inOrder); i++ {
		a, _ := parseBackupSet(inOrder[i-1])
		b, _ := parseBackupSet(inOrder[i])
		if !a.before(b) || b.before(a) {
			t.Errorf("%q should come before %q", a.name, b.name)
		}
	}
}

// backupSets is a zip made by hand: other rounds than the schedule, no 2x2x2, and an event that is not held.
var backupSets = map[string]string{
	"3x3x3 Round 2 Scramble Set A":                        "", // no passcode
	"3x3x3 Round 1 Scramble Set B":                        "b333b",
	"3x3x3 Round 1 Scramble Set A":                        "b333a",
	"3x3x3 Fewest Moves Round 1 Scramble Set A Attempt 1": "bfm1",
	"Clock Round 1 Scramble Set A":                        "bclock",
}

func writeBackupZip(t *testing.T, path, title, password string, sets map[string]string) string {
	t.Helper()
	pdfs := map[string][]byte{}
	passcodes := "SECRET SCRAMBLE SET PASSCODES\r\n" + title + "\r\n\r\n"
	for name, passcode := range sets {
		pdfs[name+".pdf"] = []byte("backup:" + name)
		if passcode != "" {
			passcodes += name + ": " + passcode + "\r\n"
		}
	}
	return writeZip(t, path, password, map[string][]byte{
		title + displayZipSuffix: zipBytes(t, "", pdfs),
		title + passcodeSuffix:   []byte(passcodes),
		title + " - ORDERED Computer Display PDF Passcodes - SECRET.txt": []byte("not this one: x"),
		"Interchange/" + title + ".json":                                 []byte(`{"version":"TNoodle-WCA-1.3.1","generationDate":"Feb 27, 2026 8:14:05 PM","wcif":{}}`),
	})
}

// backupRun is a run with testCompetition and its main zip, and the given backup zip.
func backupRun(t *testing.T, password string, backup func(dir string) string) (*Result, Options, error) {
	t.Helper()
	serveCompetition(t, testCompetition())
	dir := t.TempDir()
	opts := Options{
		CompetitionID: "TestOpen2026",
		ZipPath:       writeScrambleZip(t, filepath.Join(dir, "in.zip"), "Test Open 2026", password),
		Password:      password,
		OutDir:        filepath.Join(dir, "scramble"),
		BackupZipPath: backup(dir),
	}
	result, err := Run(opts)
	return result, opts, err
}

func TestRunWithBackup(t *testing.T) {
	for _, password := range []string{"", "secret"} {
		t.Run("password "+password, func(t *testing.T) {
			result, opts, err := backupRun(t, password, func(dir string) string {
				return writeBackupZip(t, filepath.Join(dir, "backup.zip"), "Spare sets 2026", password, backupSets)
			})
			if err != nil {
				t.Fatal(err)
			}

			backupDir := filepath.Join(opts.OutDir, "BACKUP")
			want := &BackupResult{
				Name:      "Spare sets 2026",
				Generated: "27 Feb 2026, 20:14",
				OutDir:    backupDir,
				Events:    []BackupEvent{{"3x3x3", 3}, {"3x3x3 Fewest Moves", 1}},
				Missing:   []string{"2x2x2"},
			}
			if !reflect.DeepEqual(result.Backup, want) {
				t.Errorf("backup = %+v, want %+v", result.Backup, want)
			}

			// core.test.mjs in the scramble-desk.github.io repo reads a copy of this file. Update both when the format changes.
			assertFile(t, filepath.Join("testdata", "passcodes-backup.txt"), result.Passcodes)
			assertLocked(t, filepath.Join("testdata", "passcodes-locked.txt"), result)

			wantWarnings := []string{
				`no passcode found for "3x3x3 Fewest Moves Round 1 Scramble Set A Attempt 1", so this PDF cannot be opened until you find its passcode`,
				`no passcode found for "BACKUP 3x3x3 Round 2 Scramble Set A", so this PDF cannot be opened until you find its passcode`,
				`the backup zip has Clock, which is not in the WCA schedule, so it was left out`,
			}
			if !reflect.DeepEqual(result.Warnings, wantWarnings) {
				t.Errorf("warnings = %q, want %q", result.Warnings, wantWarnings)
			}

			var files []string
			filepath.WalkDir(backupDir, func(path string, d fs.DirEntry, err error) error {
				if err == nil && !d.IsDir() {
					rel, _ := filepath.Rel(backupDir, path)
					files = append(files, filepath.ToSlash(rel))
				}
				return err
			})
			wantFiles := []string{
				"3x3x3/BACKUP 3x3x3 Round 1 Scramble Set A.pdf",
				"3x3x3/BACKUP 3x3x3 Round 1 Scramble Set B.pdf",
				"3x3x3/BACKUP 3x3x3 Round 2 Scramble Set A.pdf",
				"3x3x3 Fewest Moves/BACKUP 3x3x3 Fewest Moves Round 1 Scramble Set A Attempt 1.pdf",
			}
			if !sameElements(files, wantFiles) {
				t.Errorf("backup files = %q, want %q", files, wantFiles)
			}

			// The main and backup PDFs must not be swapped.
			const set = "3x3x3 Round 1 Scramble Set A"
			assertFile(t, filepath.Join(backupDir, "3x3x3", "BACKUP "+set+".pdf"), "backup:"+set)
			assertFile(t, filepath.Join(opts.OutDir, "Main Room", "2026-03-01", "02_3x3x3_r1", set+".pdf"), "pdf:"+set)

			leftovers, _ := filepath.Glob(filepath.Join(filepath.Dir(opts.OutDir), "extracted_files_*"))
			if len(leftovers) != 0 {
				t.Errorf("temporary extract folder left behind: %v", leftovers)
			}
		})
	}
}

func sameElements(a, b []string) bool {
	count := map[string]int{}
	for _, s := range a {
		count[s]++
	}
	for _, s := range b {
		count[s]--
	}
	for _, n := range count {
		if n != 0 {
			return false
		}
	}
	return true
}

func TestRunBackupErrors(t *testing.T) {
	tests := []struct {
		name     string
		password string
		backup   func(dir string) string
		want     error
	}{
		{"same zip", "", func(dir string) string { return filepath.Join(dir, "in.zip") }, ErrSameScrambles},
		{"one shared set", "", func(dir string) string {
			return writeBackupZip(t, filepath.Join(dir, "b.zip"), "X", "", map[string]string{"3x3x3 Round 1 Scramble Set A": "p333a", "3x3x3 Round 1 Scramble Set B": "new"})
		}, ErrSameScrambles},
		{"no event of the competition", "", func(dir string) string {
			return writeBackupZip(t, filepath.Join(dir, "b.zip"), "X", "", map[string]string{"Clock Round 1 Scramble Set A": "c"})
		}, ErrNoBackupSets},
		{"not from TNoodle", "", func(dir string) string {
			return writeZip(t, filepath.Join(dir, "b.zip"), "", map[string][]byte{"photo.jpg": nil})
		}, ErrNotTNoodleZip},
		{"password missing", "", func(dir string) string {
			return writeBackupZip(t, filepath.Join(dir, "b.zip"), "X", "secret", backupSets)
		}, ErrPasswordRequired},
		{"other password", "secret", func(dir string) string {
			return writeBackupZip(t, filepath.Join(dir, "b.zip"), "X", "other", backupSets)
		}, ErrWrongPassword},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, opts, err := backupRun(t, tt.password, tt.backup)
			var backupErr *BackupError
			if !errors.Is(err, tt.want) || !errors.As(err, &backupErr) {
				t.Errorf("err = %v, want a BackupError with %v", err, tt.want)
			}
			if _, err := os.Stat(opts.OutDir); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("a failed run left %s behind (err = %v)", opts.OutDir, err)
			}
		})
	}
}

func TestRunMainZipErrorIsNotABackupError(t *testing.T) {
	serveCompetition(t, testCompetition())
	dir := t.TempDir()
	_, err := Run(Options{
		CompetitionID: "X",
		ZipPath:       writeScrambleZip(t, filepath.Join(dir, "in.zip"), "Other Comp", ""),
		OutDir:        filepath.Join(dir, "out"),
		BackupZipPath: writeBackupZip(t, filepath.Join(dir, "b.zip"), "X", "", backupSets),
	})
	var backupErr *BackupError
	if !errors.Is(err, ErrZipMismatch) || errors.As(err, &backupErr) {
		t.Errorf("err = %v, want a plain ErrZipMismatch", err)
	}
}

// A room or venue may have the name of the backup folder. Their PDFs must stay apart.
func TestRunPlaceNamedBackup(t *testing.T) {
	const set = "3x3x3 Round 1 Scramble Set A"
	for _, venues := range []int{1, 2} {
		t.Run(fmt.Sprint(venues, " venues"), func(t *testing.T) {
			comp := testCompetition()
			first := &comp.Schedule.Venues[0]
			first.VenueName, first.Rooms[0].RoomName = "Backup", "Backup"
			place := "Backup_"
			if venues == 2 {
				place = filepath.Join("Backup_", "Backup")
				comp.Schedule.Venues = append(comp.Schedule.Venues, Venue{VenueName: "Annex", Timezone: "Asia/Bangkok",
					Rooms: []Room{{RoomName: "Room 1", Activities: []Activity{{ActivityCode: "clock-r1"}}}}})
			}
			serveCompetition(t, comp)
			dir := t.TempDir()
			out := filepath.Join(dir, "out")
			result, err := Run(Options{
				CompetitionID: "X",
				ZipPath:       writeScrambleZip(t, filepath.Join(dir, "in.zip"), "Test Open 2026", ""),
				OutDir:        out,
				BackupZipPath: writeBackupZip(t, filepath.Join(dir, "b.zip"), "X", "", backupSets),
			})
			if err != nil {
				t.Fatal(err)
			}
			assertFile(t, filepath.Join(out, "BACKUP", "3x3x3", "BACKUP "+set+".pdf"), "backup:"+set)
			for _, ev := range result.Events {
				if ev.Event == "3x3x3" {
					assertFile(t, filepath.Join(out, place, ev.Date, ev.Folder, set+".pdf"), "pdf:"+set)
				}
			}
		})
	}
}

func TestReadGenerated(t *testing.T) {
	dir := t.TempDir()
	tests := []struct{ json, want string }{
		{`{"generationDate":"Dec 05, 2026 9:03:00 AM"}`, "5 Dec 2026, 09:03"},
		{`{"generationDate":"some other format"}`, "some other format"}, // show it as it is
		{`{}`, ""},
		{`not json`, ""},
	}
	for _, tt := range tests {
		path := writeZip(t, filepath.Join(dir, "z.zip"), "", map[string][]byte{"Interchange/X.json": []byte(tt.json)})
		if got := readGenerated(path, "X", ""); got != tt.want {
			t.Errorf("readGenerated(%s) = %q, want %q", tt.json, got, tt.want)
		}
	}
	if got := readGenerated(filepath.Join(dir, "z.zip"), "Y", ""); got != "" {
		t.Errorf("zip without the file: got %q", got)
	}
}
