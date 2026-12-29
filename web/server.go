// Package web serves a local page for running the organizer from a browser.
package web

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"scramble-organizer/organizer"
)

//go:embed index.html
var indexHTML []byte

// maxUploadBytes is a variable so tests can lower it.
var maxUploadBytes int64 = 1 << 30 // 1 GiB

type server struct {
	mu     sync.Mutex
	latest []*download // the newest result, kept in memory only: PDFs, without passcodes
}

// download is a finished result waiting for the browser to fetch it.
type download struct {
	token    string
	fileName string
	data     []byte
}

// Serve listens on 127.0.0.1 only (the page handles secret passcodes), optionally
// opens the page in the default browser, and blocks until the server stops.
func Serve(port int, openBrowser bool) error {
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		// The port is taken: let the OS pick a free one.
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
	}

	s := &server{}
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/api/organize", s.sameOrigin(s.handleOrganize))
	mux.HandleFunc("/api/download", s.handleDownload)

	url := "http://" + ln.Addr().String()
	fmt.Println("Scramble Organizer is running at", url)
	fmt.Println("Keep this window open while you use the page. Close it to stop the program.")
	if !openBrowser || openInOS(url) != nil {
		fmt.Println("Open this address in your browser:", url)
	}

	return http.Serve(ln, mux)
}

func (s *server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(indexHTML)
}

type organizeResponse struct {
	Result      *organizer.Result `json:"result,omitempty"`
	DownloadURL string            `json:"downloadUrl,omitempty"`
	FileName    string            `json:"fileName,omitempty"`
	// Set only when there was a backup zip.
	BackupDownloadURL string `json:"backupDownloadUrl,omitempty"`
	BackupFileName    string `json:"backupFileName,omitempty"`

	Passcodes string `json:"passcodes,omitempty"` // secret: for the page's copy button, never in the zip
	// The same passcodes as a locked file for the phone, and the words that open it. The words are secret too.
	LockedFile     string `json:"lockedFile,omitempty"`
	LockedFileName string `json:"lockedFileName,omitempty"`
	LockedWords    string `json:"lockedWords,omitempty"`

	Error        string `json:"error,omitempty"`
	NeedPassword bool   `json:"needPassword,omitempty"`
}

func (s *server) handleOrganize(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
	competitionID := strings.TrimSpace(r.FormValue("competitionId"))
	password := r.FormValue("password")

	upload, _, err := r.FormFile("zip")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeJSON(w, http.StatusRequestEntityTooLarge, organizeResponse{Error: userError(err, competitionID)})
			return
		}
		writeJSON(w, http.StatusBadRequest, organizeResponse{Error: "Please attach the scramble zip file."})
		return
	}
	defer upload.Close()
	if competitionID == "" {
		writeJSON(w, http.StatusBadRequest, organizeResponse{Error: "Please enter the Competition ID."})
		return
	}

	zipPath, err := saveTemp(upload)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, organizeResponse{Error: "Could not save the uploaded file: " + err.Error()})
		return
	}
	defer os.Remove(zipPath)

	// The backup zip is optional.
	var backupZipPath string
	if backup, _, err := r.FormFile("backupZip"); err == nil {
		defer backup.Close()
		backupZipPath, err = saveTemp(backup)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, organizeResponse{Error: "Could not save the uploaded backup file: " + err.Error()})
			return
		}
		defer os.Remove(backupZipPath)
	} else if !errors.Is(err, http.ErrMissingFile) {
		writeJSON(w, http.StatusBadRequest, organizeResponse{Error: "Could not read the backup zip file: " + err.Error()})
		return
	}

	// Sort into a temporary folder, then hand the browser a zip of it.
	workDir, err := os.MkdirTemp("", "scramble-output-")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, organizeResponse{Error: "Could not create a temporary folder: " + err.Error()})
		return
	}
	defer os.RemoveAll(workDir)

	outDir := filepath.Join(workDir, "scramble")
	result, err := organizer.Run(organizer.Options{
		CompetitionID: competitionID,
		ZipPath:       zipPath,
		Password:      password,
		OutDir:        outDir,
		BackupZipPath: backupZipPath,
		BackupOutDir:  filepath.Join(workDir, "backup"),
	})
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, organizeResponse{
			Error:        userError(err, competitionID),
			NeedPassword: errors.Is(err, organizer.ErrPasswordRequired) || errors.Is(err, organizer.ErrWrongPassword),
		})
		return
	}

	main, err := newDownload(outDir, result.CompetitionName+" - Sorted Scrambles.zip")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, organizeResponse{Error: "Could not create the result zip: " + err.Error()})
		return
	}
	locked, words, err := result.LockPasscodes()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, organizeResponse{Error: "Could not lock the passcodes: " + err.Error()})
		return
	}
	downloads := []*download{main}
	resp := organizeResponse{
		Result:      result,
		DownloadURL: main.url(),
		FileName:    main.fileName,
		Passcodes:   result.Passcodes,
		LockedFile:  string(locked),
		// Not the name that Scramble Desk gives its own locked files: those have other words.
		LockedFileName: result.CompetitionName + " - Locked Passcodes from Organizer.txt",
		LockedWords:    words,
	}

	if result.Backup != nil {
		backup, err := newDownload(result.Backup.OutDir, result.CompetitionName+" - BACKUP Scrambles.zip")
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, organizeResponse{Error: "Could not create the backup zip: " + err.Error()})
			return
		}
		downloads = append(downloads, backup)
		resp.BackupDownloadURL = backup.url()
		resp.BackupFileName = backup.fileName
	}

	s.mu.Lock()
	s.latest = downloads
	s.mu.Unlock()

	// The path points into the deleted temporary folder; the page does not need it.
	result.OutDir = ""
	writeJSON(w, http.StatusOK, resp)
}

// newDownload zips dir into a download with a fresh token.
func newDownload(dir, fileName string) (*download, error) {
	data, err := zipDir(dir)
	if err != nil {
		return nil, err
	}
	return &download{token: newToken(), fileName: fileName, data: data}, nil
}

func (d *download) url() string { return "/api/download?token=" + d.token }

func (s *server) handleDownload(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	latest := s.latest
	s.mu.Unlock()

	var d *download
	for _, candidate := range latest {
		if candidate.token == r.URL.Query().Get("token") {
			d = candidate
		}
	}
	if d == nil {
		http.Error(w, "File not found. Please organize the scrambles again.", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": d.fileName}))
	w.Header().Set("Cache-Control", "no-store")
	w.Write(d.data)
}

// zipDir zips every file under dir, with paths relative to dir.
func zipDir(dir string) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = filepath.ToSlash(rel)
		header.Method = zip.Deflate

		dst, err := zw.CreateHeader(header)
		if err != nil {
			return err
		}
		src, err := os.Open(path)
		if err != nil {
			return err
		}
		defer src.Close()
		_, err = io.Copy(dst, src)
		return err
	})
	if err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func newToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// sameOrigin rejects requests sent by other websites open in the same browser.
func (s *server) sameOrigin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if origin := r.Header.Get("Origin"); origin != "" && origin != "http://"+r.Host {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}

// userError turns an organizer error into a message for the page.
func userError(err error, competitionID string) string {
	var backupErr *organizer.BackupError
	if errors.As(err, &backupErr) {
		return backupError(backupErr)
	}

	switch {
	case errors.Is(err, organizer.ErrPasswordRequired):
		return "This zip file is password-protected. Enter its password and try again."
	case errors.Is(err, organizer.ErrWrongPassword):
		return "The zip password is incorrect."
	case errors.Is(err, organizer.ErrCompetitionNotFound):
		return fmt.Sprintf("Competition %q was not found on the WCA website. Check the Competition ID.", competitionID)
	case errors.Is(err, organizer.ErrZipMismatch):
		return "This zip file is not for this competition, or it has no Computer Display PDFs (" + err.Error() + ")."
	case errors.Is(err, organizer.ErrUnknownEvent):
		return "Nothing was sorted: " + err.Error() + ". Update the program."
	case errors.Is(err, organizer.ErrWCAUnreachable):
		return "Could not reach the WCA website to get the schedule. Check the internet connection, then try again."
	}
	var maxErr *http.MaxBytesError
	if errors.As(err, &maxErr) {
		return fmt.Sprintf("The file is too large (the limit is %d MB).", maxErr.Limit>>20)
	}
	return "Something went wrong: " + err.Error()
}

// backupError is userError for a problem with the backup zip.
func backupError(err *organizer.BackupError) string {
	switch {
	case errors.Is(err, organizer.ErrPasswordRequired):
		return "The backup zip is password-protected. Enter its password and try again. Both zip files must have the same password."
	case errors.Is(err, organizer.ErrWrongPassword):
		return "The password does not open the backup zip. Both zip files must have the same password."
	case errors.Is(err, organizer.ErrSameScrambles):
		return "The backup zip holds the same scrambles as the main zip. Generate another zip in TNoodle and use that one."
	case errors.Is(err, organizer.ErrNoBackupSets):
		return "The backup zip has no sets for the events of this competition."
	case errors.Is(err, organizer.ErrNotTNoodleZip):
		return "The backup zip has no Computer Display PDFs. Choose the zip file generated by TNoodle."
	}
	return "There is a problem with the backup zip: " + err.Err.Error()
}

func saveTemp(src io.Reader) (string, error) {
	f, err := os.CreateTemp("", "scramble-upload-*.zip")
	if err != nil {
		return "", err
	}
	defer f.Close()

	if _, err := io.Copy(f, src); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), f.Close()
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store") // the browser must not keep the passcodes on disk
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// openInOS opens a URL with the operating system's default browser.
func openInOS(target string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", target)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
	default:
		cmd = exec.Command("xdg-open", target)
	}
	return cmd.Start()
}
