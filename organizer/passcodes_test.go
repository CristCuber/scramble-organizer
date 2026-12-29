package organizer

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// lockedWords open testdata/passcodes-locked.txt.
const lockedWords = "test word only here"

// unlock opens a locked file as the phone does.
func unlock(file []byte, words string) (string, error) {
	var f lockedFile
	if err := json.Unmarshal(file, &f); err != nil {
		return "", err
	}
	gcm, err := f.cipher(words)
	if err != nil {
		return "", err
	}
	plain, err := gcm.Open(nil, f.IV, f.Data, nil)
	return string(plain), err
}

// assertLocked checks that the file at path holds the passcodes of result.
// core.test.mjs in the scramble-desk.github.io repo opens a copy of this file. When the format changes,
// run the tests once with UPDATE_TESTDATA=1 to write a new one, and copy it there.
func assertLocked(t *testing.T, path string, result *Result) {
	t.Helper()
	if os.Getenv("UPDATE_TESTDATA") != "" {
		file, err := result.list.lock(lockedWords)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, file, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	file, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := unlock(file, lockedWords)
	if err != nil {
		t.Fatalf("opening %s: %v", path, err)
	}
	want, _ := json.Marshal(result.list)
	if got != string(want) {
		t.Errorf("%s holds\n%s\nwant\n%s", path, got, want)
	}
}

func TestLockPasscodes(t *testing.T) {
	r := &Result{list: passcodeList{Competition: "Test Open", Done: []int{}, Rounds: []passcodeRound{
		{Date: "2026-03-01", Time: "09:00", Venue: "Café <1>", Room: "Main", Event: "3x3x3", Round: 1, Sets: []passcodeSet{{Name: "Set A", Code: "p333a"}}},
	}}}
	file, words, err := r.LockPasscodes()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(file), "p333a") || strings.Contains(string(file), "Test Open") {
		t.Errorf("the locked file can be read: %s", file)
	}
	got, err := unlock(file, words)
	if err != nil {
		t.Fatal(err)
	}
	var list passcodeList
	if err := json.Unmarshal([]byte(got), &list); err != nil || list.text() != r.list.text() {
		t.Errorf("list = %s, %v", got, err)
	}
	// The phone needs "done". It must not find "backup" or "used" in a list without backup sets.
	if !strings.Contains(got, `"done":[]`) || strings.Contains(got, `"backup"`) || strings.Contains(got, `"used"`) {
		t.Errorf("list = %s", got)
	}
	if _, err := unlock(file, "other words are wrong"); err == nil {
		t.Error("the file opens with other words")
	}

	again, otherWords, err := r.LockPasscodes()
	if err != nil || otherWords == words || string(again) == string(file) {
		t.Errorf("a second file must have new words: %q, %q, %v", words, otherWords, err)
	}
}

func TestWordList(t *testing.T) {
	words := strings.Fields(wordList)
	seen := map[string]bool{}
	for _, w := range words {
		if strings.Trim(w, "abcdefghijklmnopqrstuvwxyz") != "" {
			t.Errorf("%q: the phone reads only the letters a to z", w)
		}
		seen[w] = true
	}
	if len(words) != 1024 || len(seen) != 1024 {
		t.Errorf("%d words, %d different ones, want 1024", len(words), len(seen))
	}
	got, err := randomWords()
	if err != nil || len(strings.Fields(got)) != 4 {
		t.Errorf("randomWords() = %q, %v", got, err)
	}
}
