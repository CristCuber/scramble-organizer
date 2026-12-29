package organizer

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"strings"

	"golang.org/x/crypto/pbkdf2"
)

// passcodeList holds the secret passcodes for Scramble Desk on the phone: as text to copy, or as a locked file.
// Its JSON is what parsePasscodes in core.js of the scramble-desk.github.io repo returns. Change both together.
type passcodeList struct {
	Competition string            `json:"competition"`
	Rounds      []passcodeRound   `json:"rounds"`
	Done        []int             `json:"done"` // sets that were opened: none yet, but the phone needs the field
	Backup      *passcodeBackup   `json:"backup,omitempty"`
	Used        *[]map[string]int `json:"used,omitempty"` // backup sets that were opened: empty, and only there together with Backup
}

type passcodeRound struct {
	Date  string        `json:"date"`
	Time  string        `json:"time"`
	Venue string        `json:"venue"`
	Room  string        `json:"room"`
	Event string        `json:"event"`
	Round int           `json:"round"`
	Sets  []passcodeSet `json:"sets"`
}

type passcodeBackup struct {
	Name string        `json:"name"`
	Sets []passcodeSet `json:"sets"`
}

type passcodeSet struct {
	Event string `json:"event,omitempty"` // only for a backup set, as is Round
	Round int    `json:"round,omitempty"`
	Name  string `json:"name"` // "Set A", or "Attempt 1"
	Code  string `json:"code"`
}

// text writes the list as the lines that the user copies to the phone.
func (l passcodeList) text() string {
	var out strings.Builder
	header := passcodeHeader
	if l.Backup != nil {
		header = passcodeHeaderWithBackup // the phone must not read a list with backup sets as one without them
	}
	fmt.Fprintf(&out, "%s%s\n", header, l.Competition)
	for _, r := range l.Rounds {
		fmt.Fprintf(&out, "\n%s %s | %s | %s\n", r.Date, r.Time, r.Venue, r.Room)
		for _, s := range r.Sets {
			fmt.Fprintf(&out, "%s Round %d %s: %s\n", r.Event, r.Round, s.Name, s.Code)
		}
	}
	if l.Backup != nil {
		fmt.Fprintf(&out, "\n%s%s\n", backupHeader, l.Backup.Name)
		for _, s := range l.Backup.Sets {
			fmt.Fprintf(&out, "%s Round %d %s: %s\n", s.Event, s.Round, s.Name, s.Code)
		}
	}
	return out.String()
}

// lockIterations makes guessing the words slow. The phone reads the number from the file.
const lockIterations = 600000

// lockedFile is the file that Scramble Desk opens with the words: see seal in core.js. JSON writes the bytes as base64.
type lockedFile struct {
	Version    int    `json:"scrambleChecklist"`
	Iterations int    `json:"iterations"`
	Salt       []byte `json:"salt"`
	IV         []byte `json:"iv"`
	Data       []byte `json:"data"`
}

// lock encrypts the list with AES-256-GCM and a key made from words.
func (l passcodeList) lock(words string) ([]byte, error) {
	plain, err := json.Marshal(l)
	if err != nil {
		return nil, err
	}
	file := lockedFile{Version: 1, Iterations: lockIterations, Salt: make([]byte, 16), IV: make([]byte, 12)}
	for _, b := range [][]byte{file.Salt, file.IV} {
		if _, err := rand.Read(b); err != nil {
			return nil, err
		}
	}
	gcm, err := file.cipher(words)
	if err != nil {
		return nil, err
	}
	file.Data = gcm.Seal(nil, file.IV, plain, nil)
	return json.Marshal(file)
}

func (f lockedFile) cipher(words string) (cipher.AEAD, error) {
	block, err := aes.NewCipher(pbkdf2.Key([]byte(words), f.Salt, f.Iterations, 32, sha256.New))
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// LockPasscodes returns the passcodes as a locked file for Scramble Desk, and the 4 new words that open it.
func (r *Result) LockPasscodes() (file []byte, words string, err error) {
	if words, err = randomWords(); err != nil {
		return nil, "", err
	}
	file, err = r.list.lock(words)
	return file, words, err
}

// wordList has the same 1024 words as words.js in the scramble-desk.github.io repo, but the phone takes any words.
//
//go:embed words.txt
var wordList string

// randomWords picks 4 of 1024 words: 40 random bits.
func randomWords() (string, error) {
	all := strings.Fields(wordList)
	var numbers [4]uint16
	if err := binary.Read(rand.Reader, binary.BigEndian, &numbers); err != nil {
		return "", err
	}
	words := make([]string, len(numbers))
	for i, n := range numbers {
		words[i] = all[int(n)%len(all)]
	}
	return strings.Join(words, " "), nil
}
