package organizer

import (
	"bufio"
	"encoding/json"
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
)

const (
	wcifURL       = "https://www.worldcubeassociation.org/api/v0/competitions/%s/wcif/public"
	dateLayout    = "2006-01-02"
	outputDirName = "scramble"
	passcodeOut   = "sortedPasscode.txt"
)

type Org struct{}

func NewOrganizer() *Org {
	return &Org{}
}

// OrganizScramble asks for a WCA competition id, unpacks "<competition name>.zip"
// (found next to the executable) and sorts its computer-display PDFs into
// scramble/<venue>/<room>/<date>/<order>_<event>_r<round>, writing the passcodes
// in schedule order to scramble/sortedPasscode.txt.
func (o *Org) OrganizScramble() error {
	stdin := bufio.NewScanner(os.Stdin)

	competitionID := prompt(stdin, "Enter competition id: ")
	competition, err := getWCIF(competitionID)
	if err != nil {
		return err
	}

	events, err := buildEventDetails(competition)
	if err != nil {
		return err
	}

	exePath, err := os.Executable()
	if err != nil {
		return err
	}
	exeDir := filepath.Dir(exePath)

	scrambleZip := filepath.Join(exeDir, competition.CompetitionName+".zip")
	if _, err := os.Stat(scrambleZip); err != nil {
		return fmt.Errorf("scramble zip not found: %w", err)
	}

	password := ""
	encrypted, err := isZipEncrypted(scrambleZip)
	if err != nil {
		return fmt.Errorf("checking zip encryption: %w", err)
	}
	if encrypted {
		fmt.Println("The ZIP file is password-protected.")
		password = prompt(stdin, "Enter the password: ")
	}
	if err := stdin.Err(); err != nil {
		return fmt.Errorf("reading input: %w", err)
	}

	// The extracted files include the secret passcodes, so always remove them.
	// Extract next to the output so the PDFs can be moved with os.Rename (same drive).
	extractDir, err := os.MkdirTemp(exeDir, "extracted_files_")
	if err != nil {
		return err
	}
	defer func() {
		if err := os.RemoveAll(extractDir); err != nil {
			fmt.Println("Error removing extraction folder:", err)
		}
	}()

	displayZipName := competition.CompetitionName + " - Computer Display PDFs.zip"
	passcodeName := competition.CompetitionName + " - Computer Display PDF Passcodes - SECRET.txt"

	if err := extractFiles(scrambleZip, extractDir, password, displayZipName, passcodeName); err != nil {
		return err
	}

	displayDir := filepath.Join(extractDir, "scramble_display")
	if err := extractAll(filepath.Join(extractDir, displayZipName), displayDir); err != nil {
		return err
	}

	passcodes, err := readPasscodes(filepath.Join(extractDir, passcodeName))
	if err != nil {
		return err
	}

	return writeOutput(events, passcodes, displayDir, filepath.Join(exeDir, outputDirName))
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

				ed := EventDetail{
					EventCode:      code,
					EventName:      EventCodeToFullMap[code],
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

// writeOutput moves every event's PDFs into its folder under outDir and
// writes the passcodes, grouped by date, in schedule order.
func writeOutput(events []EventDetail, passcodes map[string]string, displayDir, outDir string) error {
	if err := os.MkdirAll(outDir, os.ModePerm); err != nil {
		return err
	}

	file, err := os.Create(filepath.Join(outDir, passcodeOut))
	if err != nil {
		return err
	}
	defer file.Close()

	w := bufio.NewWriter(file)
	currentDate := ""

	for i, event := range events {
		date := event.EventStartTime.Format(dateLayout)
		if date != currentDate {
			currentDate = date
			fmt.Fprintln(w, date)
		}

		eventDir := filepath.Join(outDir, event.EventVenue, event.EventRoom, date, strconv.Itoa(i+1)+"_"+event.folderName())
		if err := os.MkdirAll(eventDir, os.ModePerm); err != nil {
			return err
		}

		for _, set := range event.scrambleSets() {
			fileName := set.name + ".pdf"
			if err := os.Rename(filepath.Join(displayDir, fileName), filepath.Join(eventDir, fileName)); err != nil {
				return fmt.Errorf("moving %q: %w", fileName, err)
			}

			passcode, ok := passcodes[set.name]
			if !ok {
				fmt.Printf("Warning: no passcode found for %q\n", set.name)
			}
			fmt.Fprintf(w, "%s: %s\n", set.label, passcode)
		}
	}

	// bufio.Writer keeps the first write error and returns it from Flush.
	if err := w.Flush(); err != nil {
		return err
	}
	return file.Close()
}

func getWCIF(competitionID string) (WCACompetition, error) {
	var competition WCACompetition

	resp, err := http.Get(fmt.Sprintf(wcifURL, url.PathEscape(competitionID)))
	if err != nil {
		return competition, fmt.Errorf("calling WCIF API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return competition, fmt.Errorf("WCIF API returned %s for competition %q", resp.Status, competitionID)
	}

	if err := json.NewDecoder(resp.Body).Decode(&competition); err != nil {
		return competition, fmt.Errorf("decoding WCIF: %w", err)
	}

	return competition, nil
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
		return fmt.Errorf("%q not found in %s", name, zipPath)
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
		return fmt.Errorf("opening %q: %w", f.Name, err)
	}
	defer src.Close()

	dst, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return fmt.Errorf("extracting %q: %w", f.Name, err)
	}
	return dst.Close()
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

func prompt(scanner *bufio.Scanner, message string) string {
	fmt.Print(message)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func getAlphabetFromOrder(num int) string {
	if num < 1 || num > 26 {
		return ""
	}
	return string(rune('A' + num - 1))
}
