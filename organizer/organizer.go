package organizer

import (
	"bufio"
	"compress/flate"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata" // embed the timezone database: Windows has none for time.LoadLocation

	"github.com/yeka/zip"
	"golang.org/x/text/unicode/norm"
)

const (
	wcifURL    = "https://www.worldcubeassociation.org/api/v0/competitions/%s/wcif/version/2"
	dateLayout = "2006-01-02"

	// passcodeHeader starts Result.Passcodes. core.js in the scramble-desk.github.io repo reads this format: change both together.
	// The words stay from the first name of that page, because phones look for them.
	passcodeHeader = "Scramble checklist v1: "
	// A list with backup sets has its own version, so that an older version of Scramble Desk refuses it.
	// Its backup sets follow the backupHeader line.
	passcodeHeaderWithBackup = "Scramble checklist v2: "
	backupHeader             = "Backup sets | "

	// TNoodle's file names, after the competition's name.
	displayZipSuffix = " - Computer Display PDFs.zip"
	passcodeSuffix   = " - Computer Display PDF Passcodes - SECRET.txt"
)

// wcaClient calls the WCA website. The timeout covers the whole reply, so a bad connection cannot hang the program.
var wcaClient = &http.Client{Timeout: 30 * time.Second}

var (
	// ErrPasswordRequired means the scramble zip is encrypted and no password was given.
	ErrPasswordRequired = errors.New("the scramble zip is password-protected")
	// ErrWrongPassword means the scramble zip could not be decrypted with the given password.
	ErrWrongPassword = errors.New("wrong password for the scramble zip")
	// ErrCompetitionNotFound means the WCA has no competition with the given id.
	ErrCompetitionNotFound = errors.New("competition not found on the WCA website")
	// ErrZipMismatch means the zip lacks the files TNoodle makes for this competition.
	ErrZipMismatch = errors.New("the zip does not belong to this competition")
	// ErrWCAUnreachable means the WCA website did not answer: no internet, or too slow.
	ErrWCAUnreachable = errors.New("could not reach the WCA website")
	// ErrUnknownEvent means the schedule has an event that EventCodeToFullMap lacks, such as a new WCA event.
	ErrUnknownEvent = errors.New("this version of the program does not know an event in the WCA schedule")
	// ErrOutputNotEmpty means OutDir already holds files, which would mix with the new ones.
	ErrOutputNotEmpty = errors.New("the output folder already has files in it")
)

// Options describes one organizing run.
type Options struct {
	CompetitionID string // WCA competition id, e.g. "PinklaoCubingMaster2026"
	ZipPath       string // TNoodle scramble zip
	Password      string // only needed when the zip is encrypted
	OutDir        string // folder that receives the sorted PDFs; it must be empty or not exist yet

	// BackupZipPath is an optional second TNoodle zip with spare sets. It can be made for
	// any competition or by hand, but must have the same password as the main zip.
	// Its PDFs go into the folder backupDirName in OutDir.
	BackupZipPath string
}

// Result summarises what Run produced.
type Result struct {
	CompetitionName string        `json:"competitionName"`
	OutDir          string        `json:"outDir"`
	Events          []EventResult `json:"events"`
	Warnings        []string      `json:"warnings"`
	Backup          *BackupResult `json:"backup,omitempty"` // nil without a backup zip

	// Passcodes lists the secret passcodes in schedule order, as text for Scramble Desk on the phone.
	// Run keeps it in memory only, so that it never sits next to the PDFs by accident.
	Passcodes string       `json:"-"`
	list      passcodeList // the same, for LockPasscodes
}

// EventResult is one scheduled event folder.
type EventResult struct {
	Order   int      `json:"order"`
	Date    string   `json:"date"`
	Venue   string   `json:"venue"`
	Room    string   `json:"room"`
	Event   string   `json:"event"` // full event name, e.g. "3x3x3 One-Handed"
	Round   int      `json:"round"`
	Attempt int      `json:"attempt,omitempty"` // only for attempt-based events (FMC, MBLD)
	Folder  string   `json:"folder"`
	Sets    []string `json:"sets"` // scramble set names moved into the folder
}

// Run sorts the computer-display PDFs of opts.ZipPath into
// OutDir/<room>/<date>/<order>_<event>_r<round>, with a <venue> folder above
// the rooms when the schedule has more than one venue, and returns the
// passcodes in schedule order in Result.Passcodes. With opts.BackupZipPath it
// also sorts that zip into OutDir/BACKUP/<event>. A failed run leaves OutDir as it was.
func Run(opts Options) (*Result, error) {
	outDir, err := prepareOutDir(opts.OutDir)
	if err != nil {
		return nil, err
	}
	hasBackup := opts.BackupZipPath != ""

	if err := checkPassword(opts.ZipPath, opts.Password); err != nil {
		return nil, err
	}
	if hasBackup {
		if err := checkPassword(opts.BackupZipPath, opts.Password); err != nil {
			return nil, &BackupError{err}
		}
	}

	competition, err := getWCIF(opts.CompetitionID)
	if err != nil {
		return nil, err
	}

	events, err := buildEventDetails(competition)
	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Dir(outDir), os.ModePerm); err != nil {
		return nil, err
	}

	// The extracted files include the secret passcodes, so always remove them.
	// Extract next to the output so the PDFs can be moved with os.Rename (same drive).
	extractDir, err := os.MkdirTemp(filepath.Dir(outDir), "extracted_files_")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(extractDir)

	title, err := findZipTitle(opts.ZipPath, competition)
	if err != nil {
		return nil, err
	}
	zipped, err := unpackZip(opts.ZipPath, title, opts.Password, filepath.Join(extractDir, "main"))
	if err != nil {
		return nil, err
	}

	result := &Result{
		CompetitionName: competition.CompetitionName,
		OutDir:          outDir,
	}
	sortedDir := filepath.Join(extractDir, "sorted")
	if err := writeOutput(events, zipped.passcodes, zipped.displayDir, sortedDir, result); err != nil {
		return nil, err
	}

	if hasBackup {
		title, err := findBackupTitle(opts.BackupZipPath)
		if err != nil {
			return nil, &BackupError{err}
		}
		backup, err := unpackZip(opts.BackupZipPath, title, opts.Password, filepath.Join(extractDir, "backup"))
		if err != nil {
			return nil, &BackupError{err}
		}
		if sharesPasscode(zipped.passcodes, backup.passcodes) {
			return nil, &BackupError{ErrSameScrambles}
		}
		result.Backup = &BackupResult{
			Name:      title,
			Generated: readGenerated(opts.BackupZipPath, title, opts.Password),
			OutDir:    filepath.Join(outDir, backupDirName),
		}
		if err := sortBackup(events, backup, filepath.Join(sortedDir, backupDirName), result); err != nil {
			return nil, &BackupError{err}
		}
	}

	if err := moveContents(sortedDir, outDir); err != nil {
		return nil, err
	}
	result.Passcodes = result.list.text()
	return result, nil
}

// prepareOutDir returns the absolute path of an output folder, which must be empty or missing.
func prepareOutDir(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	return abs, checkEmpty(abs)
}

// checkPassword returns ErrPasswordRequired when the zip is encrypted and there is no password.
func checkPassword(zipPath, password string) error {
	encrypted, err := isZipEncrypted(zipPath)
	if err != nil {
		return fmt.Errorf("opening scramble zip: %w", err)
	}
	if encrypted && password == "" {
		return ErrPasswordRequired
	}
	return nil
}

// unpackedZip is what a TNoodle zip holds that the organizer needs.
type unpackedZip struct {
	displayDir string            // folder with the computer-display PDFs
	passcodes  map[string]string // scramble set name -> passcode
}

// unpackZip extracts the computer-display PDFs and their passcodes into dir.
// title is the name that the file names in the zip start with.
func unpackZip(zipPath, title, password, dir string) (*unpackedZip, error) {
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return nil, err
	}
	displayZipName, passcodeName := title+displayZipSuffix, title+passcodeSuffix
	if err := extractFiles(zipPath, dir, password, displayZipName, passcodeName); err != nil {
		return nil, err
	}

	displayDir := filepath.Join(dir, "scramble_display")
	if err := extractAll(filepath.Join(dir, displayZipName), displayDir); err != nil {
		return nil, err
	}
	passcodes, err := readPasscodes(filepath.Join(dir, passcodeName))
	if err != nil {
		return nil, err
	}
	return &unpackedZip{displayDir, passcodes}, nil
}

// checkEmpty returns ErrOutputNotEmpty when dir holds anything but Finder's .DS_Store.
func checkEmpty(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	for _, entry := range entries {
		if entry.Name() != ".DS_Store" {
			return fmt.Errorf("%w: %s", ErrOutputNotEmpty, dir)
		}
	}
	return nil
}

// moveContents moves everything in srcDir into destDir, on the same drive.
func moveContents(srcDir, destDir string) error {
	if err := os.MkdirAll(srcDir, os.ModePerm); err != nil { // missing when the schedule has no events
		return err
	}
	if err := os.MkdirAll(destDir, os.ModePerm); err != nil {
		return err
	}
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := os.Rename(filepath.Join(srcDir, entry.Name()), filepath.Join(destDir, entry.Name())); err != nil {
			return err
		}
	}
	return nil
}

// buildEventDetails turns the schedule's event activities into EventDetails sorted by start time.
func buildEventDetails(competition WCACompetition) ([]EventDetail, error) {
	var events []EventDetail

	for _, venue := range competition.Schedule.Venues {
		// WCIF times are UTC; dates in folder names must follow the venue's own day.
		loc, err := time.LoadLocation(venue.Timezone)
		if err != nil {
			return nil, fmt.Errorf("venue %q: invalid timezone %q: %w", venue.VenueName, venue.Timezone, err)
		}

		for _, room := range venue.Rooms {
			for _, activity := range room.Activities {
				if strings.HasPrefix(activity.ActivityCode, "other-") {
					continue
				}

				code, parts, err := parseActivityCode(activity.ActivityCode)
				if err != nil {
					return nil, err
				}

				name, ok := EventCodeToFullMap[code]
				if !ok {
					return nil, fmt.Errorf("%w: %q (%s)", ErrUnknownEvent, activity.ActivityName, code)
				}

				ed := EventDetail{
					EventCode:      code,
					EventName:      name,
					EventVenue:     venue.VenueName,
					EventRoom:      room.RoomName,
					EventRound:     parts['r'],
					EventAttempt:   parts['a'],
					EventStartTime: activity.StartTime.In(loc),
				}

				if !ed.isAttemptBased() {
					for _, child := range activity.ChildActivities {
						_, childParts, err := parseActivityCode(child.ActivityCode)
						if err != nil {
							return nil, err
						}
						ed.EventGroups = append(ed.EventGroups, getAlphabetFromOrder(childParts['g']))
					}
				}

				events = append(events, ed)
			}
		}
	}

	sort.SliceStable(events, func(i, j int) bool {
		return events[i].EventStartTime.Before(events[j].EventStartTime)
	})

	return events, nil
}

// parseActivityCode splits a code such as "333-r1-g2" into "333" and {'r': 1, 'g': 2}.
func parseActivityCode(activityCode string) (string, map[byte]int, error) {
	parts := strings.Split(activityCode, "-")
	numbers := make(map[byte]int, len(parts)-1)

	for _, part := range parts[1:] {
		if len(part) < 2 {
			return "", nil, fmt.Errorf("invalid activity code %q", activityCode)
		}
		n, err := strconv.Atoi(part[1:])
		if err != nil {
			return "", nil, fmt.Errorf("invalid activity code %q: %w", activityCode, err)
		}
		numbers[part[0]] = n
	}

	if _, ok := numbers['r']; !ok {
		return "", nil, fmt.Errorf("activity code %q has no round", activityCode)
	}

	return parts[0], numbers, nil
}

// readPasscodes maps each scramble set name (a PDF file name without ".pdf",
// e.g. "3x3x3 Round 1 Scramble Set A") to its passcode.
func readPasscodes(path string) (map[string]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	passcodes := make(map[string]string)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		name, passcode, ok := strings.Cut(scanner.Text(), ":")
		if ok {
			passcodes[strings.TrimSpace(name)] = strings.TrimSpace(passcode)
		}
	}

	return passcodes, scanner.Err()
}

// writeOutput moves every event's PDFs into its folder under sortedDir and
// lists the passcodes, grouped by scheduled round, in result.list.
func writeOutput(events []EventDetail, passcodes map[string]string, displayDir, sortedDir string, result *Result) error {
	result.list = passcodeList{Competition: oneLine(result.CompetitionName), Done: []int{}}

	venues := make(map[string]bool)
	for _, event := range events {
		venues[event.EventVenue] = true
	}
	orderWidth := len(strconv.Itoa(len(events)))
	if orderWidth < 2 {
		orderWidth = 2
	}

	placed := make(map[string]string) // attempt's file name -> where it is now
	for i, event := range events {
		date := event.EventStartTime.Format(dateLayout)
		er := EventResult{
			Order:   i + 1,
			Date:    date,
			Venue:   event.EventVenue,
			Room:    event.EventRoom,
			Event:   event.EventName,
			Round:   event.EventRound,
			Attempt: event.EventAttempt,
			// Zeros in front keep the order right in programs that sort names letter by letter.
			Folder: fmt.Sprintf("%0*d_%s", orderWidth, i+1, event.folderName()),
		}
		place := topFolderName(er.Room)
		if len(venues) > 1 {
			place = filepath.Join(topFolderName(er.Venue), safeFolderName(er.Room))
		}
		eventDir := filepath.Join(sortedDir, place, date, er.Folder)
		if err := os.MkdirAll(eventDir, os.ModePerm); err != nil {
			return err
		}

		sets := event.scrambleSets()
		round := passcodeRound{
			Date:  date,
			Time:  event.EventStartTime.Format("15:04"),
			Venue: oneLine(er.Venue),
			Room:  oneLine(er.Room),
			Event: er.Event,
			Round: er.Round,
		}
		for _, set := range sets {
			fileName := set.name + ".pdf"
			dest := filepath.Join(eventDir, fileName)
			// An attempt can run in several rooms with the same scrambles. Groups never share a set.
			earlier, repeated := placed[fileName]
			if repeated {
				if err := copyFile(earlier, dest); err != nil {
					return fmt.Errorf("copying %q: %w", fileName, err)
				}
				result.Warnings = append(result.Warnings, fmt.Sprintf("%s is in the WCA schedule more than once, so the same PDF is also in folder %q", set.label, er.Folder))
			} else if err := os.Rename(filepath.Join(displayDir, fileName), dest); err != nil {
				return fmt.Errorf("moving %q: %w", fileName, err)
			}
			if event.isAttemptBased() {
				placed[fileName] = dest
			}
			er.Sets = append(er.Sets, set.name)

			passcode, ok := passcodes[set.name]
			if !ok && !repeated {
				result.Warnings = append(result.Warnings, fmt.Sprintf("no passcode found for %q, so this PDF cannot be opened until you find its passcode", set.name))
			}
			round.Sets = append(round.Sets, passcodeSet{Name: strings.TrimPrefix(set.label, event.roundName()+" "), Code: passcode})
		}
		if len(round.Sets) > 0 {
			result.list.Rounds = append(result.list.Rounds, round)
		}

		result.Events = append(result.Events, er)
	}

	missing, err := leftOutWarnings(events, displayDir)
	if err != nil {
		return err
	}
	result.Warnings = append(result.Warnings, missing...)
	return nil
}

func copyFile(src, dest string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dest, data, 0o644)
}

// safeFolderName makes a venue or room name usable as one folder name on macOS and Windows.
func safeFolderName(name string) string {
	name = strings.Map(func(r rune) rune {
		if r < ' ' || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '-'
		}
		return r
	}, name)
	// Windows drops dots and spaces at the end of a folder name. This also turns ".." into "".
	name = strings.TrimRight(strings.TrimSpace(name), ". ")
	if name == "" {
		return "_"
	}
	return name
}

// topFolderName is safeFolderName for a folder that sits next to the backup folder, and must not be the same one.
func topFolderName(name string) string {
	name = safeFolderName(name)
	if strings.EqualFold(name, backupDirName) { // macOS and Windows ignore the case
		return name + "_"
	}
	return name
}

// oneLine keeps a venue, room or competition name from breaking the passcode list's format.
func oneLine(name string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(name, "|", "/")), " ")
}

// leftOutWarnings reports rounds without groups and the PDFs still in displayDir
// once every scheduled set has been moved out of it, with one warning per round.
func leftOutWarnings(events []EventDetail, displayDir string) ([]string, error) {
	entries, err := os.ReadDir(displayDir)
	if err != nil {
		return nil, err
	}

	leftOut := make(map[string][]string) // round name -> set letters
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".pdf" {
			continue
		}
		round, set, ok := strings.Cut(strings.TrimSuffix(entry.Name(), ".pdf"), " Scramble Set ")
		if ok {
			leftOut[round] = append(leftOut[round], set)
		} else {
			leftOut[round] = nil // not a TNoodle name: report the file name itself
		}
	}

	hasSets := make(map[string]bool)
	for _, event := range events {
		if len(event.scrambleSets()) > 0 {
			hasSets[event.roundName()] = true
		}
	}

	var warnings []string
	reported := make(map[string]bool)
	for _, event := range events {
		round := event.roundName()

		// The round is also held elsewhere, with groups: only this room lacks them.
		if hasSets[round] && len(event.scrambleSets()) == 0 {
			warnings = append(warnings, fmt.Sprintf("%s has no groups in room %q in the WCA schedule, so its folder there is empty", round, event.EventRoom))
		}

		if reported[round] {
			continue
		}
		reported[round] = true

		sets := leftOut[round]
		delete(leftOut, round)
		if !hasSets[round] {
			warnings = append(warnings, fmt.Sprintf("%s has no groups in the WCA schedule, so its folder is empty%s", round, leftOutList(sets)))
		} else if len(sets) > 0 {
			unit := "group"
			if event.isAttemptBased() {
				unit = "attempt"
			}
			warnings = append(warnings, fmt.Sprintf("%s has scramble sets that match no %s in the WCA schedule%s", round, unit, leftOutList(sets)))
		}
	}

	unscheduled := make([]string, 0, len(leftOut))
	for round := range leftOut {
		unscheduled = append(unscheduled, round)
	}
	sort.Strings(unscheduled)
	for _, round := range unscheduled {
		warnings = append(warnings, fmt.Sprintf("%s is not in the WCA schedule%s", round, leftOutList(leftOut[round])))
	}
	return warnings, nil
}

// leftOutList is the end of a warning that names the sets left out, e.g. ". Left out: Sets A, B".
func leftOutList(sets []string) string {
	switch len(sets) {
	case 0:
		return ""
	case 1:
		return ". Left out: Set " + sets[0]
	}
	return ". Left out: Sets " + strings.Join(sets, ", ")
}

func getWCIF(competitionID string) (WCACompetition, error) {
	var competition WCACompetition

	resp, err := wcaClient.Get(fmt.Sprintf(wcifURL, url.PathEscape(competitionID)))
	if err != nil {
		return competition, fmt.Errorf("%w: %v", ErrWCAUnreachable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return competition, fmt.Errorf("%w: %q", ErrCompetitionNotFound, competitionID)
	}
	if resp.StatusCode != http.StatusOK {
		return competition, fmt.Errorf("WCIF API returned %s for competition %q", resp.Status, competitionID)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return competition, fmt.Errorf("%w: %v", ErrWCAUnreachable, err)
	}
	if err := json.Unmarshal(body, &competition); err != nil {
		return competition, fmt.Errorf("decoding WCIF: %w", err)
	}

	return competition, nil
}

// findZipTitle returns the competition name that the file names in zipPath start with.
// That is the short name when the competition was selected in TNoodle, or
// the name typed there by hand, which may be the full one.
func findZipTitle(zipPath string, competition WCACompetition) (string, error) {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", err
	}
	defer r.Close()

	files := make(map[string]bool, len(r.File))
	for _, f := range r.File {
		files[filepath.Base(f.Name)] = true
	}

	var tried []string
	seen := map[string]bool{"": true}
	short, full := tnoodleFileName(competition.ShortName), tnoodleFileName(competition.CompetitionName)
	// TNoodle strips the accents. The names that still have them are tried too, in case the files were renamed.
	for _, title := range []string{stripAccents(short), short, stripAccents(full), full} {
		if seen[title] {
			continue
		}
		seen[title] = true
		if files[title+displayZipSuffix] {
			return title, nil
		}
		tried = append(tried, strconv.Quote(title+displayZipSuffix))
	}
	return "", fmt.Errorf("%w: %s not found in it", ErrZipMismatch, strings.Join(tried, " or "))
}

// tnoodleFileName drops the characters that TNoodle leaves out of its file names.
func tnoodleFileName(name string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(`\/:*?"<>|`, r) {
			return -1
		}
		return r
	}, name)
}

// strokeLetters are the letters that stripAccents must replace itself, because Unicode does not split them.
var strokeLetters = strings.NewReplacer(
	"Ł", "L", "ł", "l", "Đ", "D", "đ", "d", "Ɨ", "I", "ɨ", "i", "Ʉ", "U", "ʉ", "u", "Ŧ", "T", "ŧ", "t",
)

// stripAccents does what TNoodle does to the file names in its zip (stripAccents of Apache Commons Lang):
// "Café" becomes "Cafe". Letters such as "ø", and Thai vowels and tone marks, stay.
func stripAccents(name string) string {
	return strings.Map(func(r rune) rune {
		if r >= 0x0300 && r <= 0x036F { // Unicode's Combining Diacritical Marks
			return -1
		}
		return r
	}, strokeLetters.Replace(norm.NFD.String(name)))
}

// extractFiles copies the named entries of zipPath (wherever they sit inside it) into destDir.
func extractFiles(zipPath, destDir, password string, names ...string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()

	wanted := make(map[string]bool, len(names))
	for _, name := range names {
		wanted[name] = true
	}

	for _, f := range r.File {
		base := filepath.Base(f.Name)
		if !wanted[base] {
			continue
		}
		if f.IsEncrypted() {
			f.SetPassword(password)
		}
		if err := extractEntry(f, filepath.Join(destDir, base)); err != nil {
			return err
		}
		delete(wanted, base)
	}

	for name := range wanted {
		return fmt.Errorf("%w: %q not found in it", ErrZipMismatch, name)
	}
	return nil
}

// extractAll extracts every file of zipPath into destDir, flattening any folders.
func extractAll(zipPath, destDir string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()

	if err := os.MkdirAll(destDir, os.ModePerm); err != nil {
		return err
	}

	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		// filepath.Base also keeps entries such as "../x" from escaping destDir.
		if err := extractEntry(f, filepath.Join(destDir, filepath.Base(f.Name))); err != nil {
			return err
		}
	}
	return nil
}

func extractEntry(f *zip.File, dest string) error {
	src, err := f.Open()
	if err != nil {
		if f.IsEncrypted() && isPasswordError(err) {
			return ErrWrongPassword
		}
		return fmt.Errorf("opening %q: %w", f.Name, err)
	}
	defer src.Close()

	dst, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		if f.IsEncrypted() && isPasswordError(err) {
			return ErrWrongPassword
		}
		return fmt.Errorf("extracting %q: %w", f.Name, err)
	}
	return dst.Close()
}

// isPasswordError reports whether an error from an encrypted entry means a wrong password.
// TNoodle's encryption cannot tell: a wrong password only gives garbled data, which then
// fails to decompress. A damaged zip looks the same, but a wrong password is far more likely.
func isPasswordError(err error) bool {
	var garbled flate.CorruptInputError
	if errors.As(err, &garbled) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	for _, target := range []error{zip.ErrPassword, zip.ErrChecksum, zip.ErrAuthentication, zip.ErrDecryption} {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}

func isZipEncrypted(zipPath string) (bool, error) {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return false, err
	}
	defer r.Close()

	for _, f := range r.File {
		if f.IsEncrypted() {
			return true, nil
		}
	}
	return false, nil
}

func getAlphabetFromOrder(num int) string {
	if num < 1 || num > 26 {
		return ""
	}
	return string(rune('A' + num - 1))
}
