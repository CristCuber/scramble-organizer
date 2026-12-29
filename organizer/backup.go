package organizer

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/yeka/zip"
)

// backupPrefix starts the file name of every backup PDF: opened, it can look the same as a main one.
const backupPrefix = "BACKUP "

// backupDirName is the folder, next to the rooms or venues, that holds the backup PDFs.
const backupDirName = "BACKUP"

var (
	// ErrNotTNoodleZip means the backup zip has no Computer Display PDFs in it.
	ErrNotTNoodleZip = errors.New("not a TNoodle zip")
	// ErrSameScrambles means the backup zip holds scrambles that the main zip has too.
	ErrSameScrambles = errors.New("it holds the same scrambles as the main zip")
	// ErrNoBackupSets means the backup zip has nothing for the events of the competition.
	ErrNoBackupSets = errors.New("it has no sets for the events of this competition")
)

// BackupError is an error about the backup zip, not the main one.
type BackupError struct{ Err error }

func (e *BackupError) Error() string { return "backup zip: " + e.Err.Error() }
func (e *BackupError) Unwrap() error { return e.Err }

// BackupResult summarises the backup zip, so that the user can check that it is the right one.
type BackupResult struct {
	Name      string        `json:"name"`      // the name that the zip's files start with; it can be any name
	Generated string        `json:"generated"` // when TNoodle made it, e.g. "27 Feb 2026, 20:14"; empty when unknown
	OutDir    string        `json:"-"`
	Events    []BackupEvent `json:"events"`
	Missing   []string      `json:"missing"` // events of the competition without a backup set
}

// BackupEvent counts the backup PDFs of one event.
type BackupEvent struct {
	Event string `json:"event"`
	Sets  int    `json:"sets"`
}

// backupSet is one computer-display PDF of the backup zip.
type backupSet struct {
	name    string // PDF file name without ".pdf"
	event   string
	round   int
	letter  string
	attempt int // 0 when the event is not attempt-based
}

var setName = regexp.MustCompile(`^(.+) Round (\d+) Scramble Set ([A-Z]+)(?: Attempt (\d+))?$`)

func parseBackupSet(name string) (backupSet, bool) {
	m := setName.FindStringSubmatch(name)
	if m == nil {
		return backupSet{}, false
	}
	set := backupSet{name: name, event: m[1], letter: m[3]}
	set.round, _ = strconv.Atoi(m[2])
	set.attempt, _ = strconv.Atoi(m[4])
	return set, true
}

// shortName is the set's name in the passcode list, e.g. "Set A" or "Set A Attempt 1".
func (s backupSet) shortName() string {
	if s.attempt > 0 {
		return fmt.Sprintf("Set %s Attempt %d", s.letter, s.attempt)
	}
	return "Set " + s.letter
}

func (s backupSet) before(other backupSet) bool {
	switch {
	case s.round != other.round:
		return s.round < other.round
	case len(s.letter) != len(other.letter):
		return len(s.letter) < len(other.letter)
	case s.letter != other.letter:
		return s.letter < other.letter
	}
	return s.attempt < other.attempt
}

// sortBackup moves the PDFs of an unpacked backup zip into sortedDir/<event>.
// The rounds and sets need not match the schedule: any set can stand in for
// any round of its event. It adds the passcodes to result.list.
func sortBackup(events []EventDetail, zipped *unpackedZip, sortedDir string, result *Result) error {
	entries, err := os.ReadDir(zipped.displayDir)
	if err != nil {
		return err
	}

	scheduled := make(map[string]bool)
	for _, event := range events {
		scheduled[event.EventName] = true
	}

	sets := make(map[string][]backupSet)
	leftOut := make(map[string]bool)
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".pdf" {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".pdf")
		set, ok := parseBackupSet(name)
		switch {
		case !ok:
			leftOut[name] = true
		case !scheduled[set.event]:
			leftOut[set.event] = true
		default:
			sets[set.event] = append(sets[set.event], set)
		}
	}
	if len(sets) == 0 {
		return ErrNoBackupSets
	}

	list := &passcodeBackup{Name: oneLine(result.Backup.Name)}

	seen := make(map[string]bool)
	for _, event := range events { // in schedule order
		name := event.EventName
		if seen[name] {
			continue
		}
		seen[name] = true

		if len(sets[name]) == 0 {
			result.Backup.Missing = append(result.Backup.Missing, name)
			continue
		}
		sort.Slice(sets[name], func(i, j int) bool { return sets[name][i].before(sets[name][j]) })

		eventDir := filepath.Join(sortedDir, name)
		if err := os.MkdirAll(eventDir, os.ModePerm); err != nil {
			return err
		}
		for _, set := range sets[name] {
			fileName := set.name + ".pdf"
			if err := os.Rename(filepath.Join(zipped.displayDir, fileName), filepath.Join(eventDir, backupPrefix+fileName)); err != nil {
				return fmt.Errorf("moving %q: %w", fileName, err)
			}
			passcode := zipped.passcodes[set.name]
			if passcode == "" {
				result.Warnings = append(result.Warnings, fmt.Sprintf("no passcode found for %q, so this PDF cannot be opened until you find its passcode", backupPrefix+set.name))
			}
			list.Sets = append(list.Sets, passcodeSet{Event: set.event, Round: set.round, Name: set.shortName(), Code: passcode})
		}
		result.Backup.Events = append(result.Backup.Events, BackupEvent{Event: name, Sets: len(sets[name])})
	}

	names := make([]string, 0, len(leftOut))
	for name := range leftOut {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		result.Warnings = append(result.Warnings, fmt.Sprintf("the backup zip has %s, which is not in the WCA schedule, so it was left out", name))
	}

	result.list.Backup, result.list.Used = list, &[]map[string]int{}
	return nil
}

// sharesPasscode reports whether a set has the same passcode in both zips.
// TNoodle makes passcodes at random, so then the scrambles are the same too.
func sharesPasscode(a, b map[string]string) bool {
	for name, passcode := range a {
		if passcode != "" && b[name] == passcode {
			return true
		}
	}
	return false
}

// findBackupTitle returns the name that the file names in a TNoodle zip start with, whatever it is.
func findBackupTitle(zipPath string) (string, error) {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return "", err
	}
	defer r.Close()

	for _, f := range r.File {
		if base := filepath.Base(f.Name); strings.HasSuffix(base, displayZipSuffix) {
			return strings.TrimSuffix(base, displayZipSuffix), nil
		}
	}
	return "", ErrNotTNoodleZip
}

// readGenerated returns when TNoodle made the zip, or "" when the zip does not say.
// It reads the file in memory only, because that file holds the scrambles in plain text.
func readGenerated(zipPath, title, password string) string {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return ""
	}
	defer r.Close()

	for _, f := range r.File {
		if filepath.Base(f.Name) != title+".json" {
			continue
		}
		if f.IsEncrypted() {
			f.SetPassword(password)
		}
		src, err := f.Open()
		if err != nil {
			return ""
		}
		defer src.Close()

		data, err := io.ReadAll(src)
		if err != nil {
			return ""
		}
		var info struct {
			GenerationDate string `json:"generationDate"`
		}
		if json.Unmarshal(data, &info) != nil {
			return ""
		}
		if t, err := time.Parse("Jan 2, 2006 3:4:5 PM", info.GenerationDate); err == nil {
			return t.Format("2 Jan 2006, 15:04")
		}
		return info.GenerationDate
	}
	return ""
}
