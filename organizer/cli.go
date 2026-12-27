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
func RunCLI(zipPath string) error {
	exeDir, err := ExeDir()
	if err != nil {
		return err
	}

	stdin := bufio.NewScanner(os.Stdin)
	opts := Options{
		CompetitionID: prompt(stdin, "Enter competition id: "),
		ZipPath:       zipPath,
		OutDir:        filepath.Join(exeDir, OutputDirName),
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
	fmt.Println("Passcodes are in", passcodeFile)
	fmt.Println("Move that file off this computer before scramblers use it.")
	return nil
}

func prompt(scanner *bufio.Scanner, message string) string {
	fmt.Print(message)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}
