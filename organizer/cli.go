package organizer

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// OutputDirName is the folder, next to the executable, that receives the sorted scrambles.
const OutputDirName = "scramble"

// BackupDirName is the folder, next to the executable, that receives the backup scrambles.
const BackupDirName = "scramble BACKUP"

// passcodeFileName is the passcode list that the terminal version leaves in the output folder.
const passcodeFileName = "sortedPasscode.txt"

// ExeDir returns the folder that holds the running executable.
func ExeDir() (string, error) {
	exePath, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(exePath), nil
}

// RunCLI asks for the competition id in the terminal and organizes the zip
// given as zipPath, or "<competition name>.zip" next to the executable when zipPath is empty.
// backupZipPath is an optional second zip with spare sets.
func RunCLI(zipPath, backupZipPath string) error {
	exeDir, err := ExeDir()
	if err != nil {
		return err
	}

	stdin := bufio.NewScanner(os.Stdin)
	opts := Options{
		CompetitionID: prompt(stdin, "Enter competition id: "),
		ZipPath:       zipPath,
		OutDir:        filepath.Join(exeDir, OutputDirName),
		BackupZipPath: backupZipPath,
		BackupOutDir:  filepath.Join(exeDir, BackupDirName),
	}

	if opts.ZipPath == "" {
		competition, err := getWCIF(opts.CompetitionID)
		if err != nil {
			return err
		}
		opts.ZipPath = filepath.Join(exeDir, competition.CompetitionName+".zip")
	}

	result, err := Run(opts)
	if errors.Is(err, ErrPasswordRequired) {
		fmt.Println("The ZIP file is password-protected.")
		opts.Password = prompt(stdin, "Enter the password: ")
		result, err = Run(opts)
	}
	if errors.Is(err, ErrOutputNotEmpty) {
		return fmt.Errorf("%w\nMove that folder to the Trash, then run again", err)
	}
	if err != nil {
		return err
	}

	passcodeFile := filepath.Join(result.OutDir, passcodeFileName)
	if err := os.WriteFile(passcodeFile, []byte(result.Passcodes), 0o600); err != nil {
		return err
	}

	for _, w := range result.Warnings {
		fmt.Println("Warning:", w)
	}
	fmt.Printf("Sorted %d events into %s\n", len(result.Events), result.OutDir)
	if b := result.Backup; b != nil {
		printBackup(b)
	}
	fmt.Println("Passcodes are in", passcodeFile)
	fmt.Println("Move that file off this computer before scramblers use it.")
	return nil
}

// printBackup says what the backup zip holds, so that the user can see that it is the right one.
func printBackup(b *BackupResult) {
	fmt.Printf("Backup zip: %q", b.Name)
	if b.Generated != "" {
		fmt.Printf(", generated %s", b.Generated)
	}
	fmt.Println(". Check that its scrambles were never used.")
	for _, event := range b.Events {
		fmt.Printf("  %s: %d\n", event.Event, event.Sets)
	}
	if len(b.Missing) > 0 {
		fmt.Println("Warning: no backup sets for:", strings.Join(b.Missing, ", "))
	}
	fmt.Println("Backup PDFs are in", b.OutDir)
}

func prompt(scanner *bufio.Scanner, message string) string {
	fmt.Print(message)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}
