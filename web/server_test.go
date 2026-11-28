package web

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"scramble-organizer/organizer"
)

func TestHandleIndex(t *testing.T) {
	s := &server{}

	rec := httptest.NewRecorder()
	s.handleIndex(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type = %q", ct)
	}
	if !bytes.Equal(rec.Body.Bytes(), indexHTML) || len(indexHTML) == 0 {
		t.Error("body is not the embedded index.html")
	}

	rec = httptest.NewRecorder()
	s.handleIndex(rec, httptest.NewRequest(http.MethodGet, "/other", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("/other status = %d, want 404", rec.Code)
	}
}

func TestSameOrigin(t *testing.T) {
	s := &server{}
	called := false
	h := s.sameOrigin(func(w http.ResponseWriter, r *http.Request) { called = true })

	tests := []struct {
		origin string
		want   int
	}{
		{"", http.StatusOK},
		{"http://127.0.0.1:8080", http.StatusOK},
		{"http://evil.example", http.StatusForbidden},
		{"https://127.0.0.1:8080", http.StatusForbidden},
	}
	for _, tt := range tests {
		called = false
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/organize", nil)
		if tt.origin != "" {
			req.Header.Set("Origin", tt.origin)
		}
		rec := httptest.NewRecorder()
		h(rec, req)
		if rec.Code != tt.want {
			t.Errorf("Origin %q: status = %d, want %d", tt.origin, rec.Code, tt.want)
		}
		if called != (tt.want == http.StatusOK) {
			t.Errorf("Origin %q: next called = %v", tt.origin, called)
		}
	}
}

func TestThaiError(t *testing.T) {
	tests := []struct {
		err  error
		want string
	}{
		{organizer.ErrPasswordRequired, "มีรหัสผ่าน"},
		{fmt.Errorf("wrap: %w", organizer.ErrWrongPassword), "รหัสผ่าน zip ไม่ถูกต้อง"},
		{organizer.ErrCompetitionNotFound, `"MyComp"`},
		{fmt.Errorf("%w: x", organizer.ErrZipMismatch), "ไม่ใช่ของการแข่งขันนี้"},
		{&http.MaxBytesError{Limit: 1}, "ไฟล์ใหญ่เกินไป"},
		{errors.New("boom"), "เกิดข้อผิดพลาด: boom"},
	}
	for _, tt := range tests {
		if got := thaiError(tt.err, "MyComp"); !strings.Contains(got, tt.want) {
			t.Errorf("thaiError(%v) = %q, want it to contain %q", tt.err, got, tt.want)
		}
	}
}

func TestZipDir(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "top.txt"), "top")
	mustWrite(t, filepath.Join(dir, "a", "b", "deep.pdf"), "deep")
	if err := os.MkdirAll(filepath.Join(dir, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}

	data, err := zipDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := readZip(t, data)
	want := map[string]string{"top.txt": "top", "a/b/deep.pdf": "deep"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("zip contents = %v, want %v", got, want)
	}

	if _, err := zipDir(filepath.Join(dir, "missing")); err == nil {
		t.Error("missing dir: want error")
	}
}

func TestNewToken(t *testing.T) {
	a, b := newToken(), newToken()
	if len(a) != 32 || a == b {
		t.Errorf("tokens %q, %q: want two different 32-char hex strings", a, b)
	}
}

func TestHandleDownload(t *testing.T) {
	s := &server{}

	rec := httptest.NewRecorder()
	s.handleDownload(rec, httptest.NewRequest(http.MethodGet, "/api/download?token=x", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("no result yet: status = %d, want 404", rec.Code)
	}

	s.latest = &download{token: "good", fileName: "ผล การแข่ง.zip", data: []byte("zipdata")}

	rec = httptest.NewRecorder()
	s.handleDownload(rec, httptest.NewRequest(http.MethodGet, "/api/download?token=bad", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("wrong token: status = %d, want 404", rec.Code)
	}

	rec = httptest.NewRecorder()
	s.handleDownload(rec, httptest.NewRequest(http.MethodGet, "/api/download?token=good", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "zipdata" {
		t.Fatalf("status = %d, body = %q", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/zip" {
		t.Errorf("Content-Type = %q", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.HasPrefix(cd, "attachment;") || !strings.Contains(cd, "filename") {
		t.Errorf("Content-Disposition = %q", cd)
	}
	if cc := rec.Header().Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q", cc)
	}
}

func TestHandleOrganizeValidation(t *testing.T) {
	s := &server{}

	rec := httptest.NewRecorder()
	s.handleOrganize(rec, httptest.NewRequest(http.MethodGet, "/api/organize", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET: status = %d", rec.Code)
	}

	rec = postOrganize(t, s, map[string]string{"competitionId": "X"}, nil)
	if resp := decode(t, rec); rec.Code != http.StatusBadRequest || !strings.Contains(resp.Error, "zip") {
		t.Errorf("no zip: status = %d, resp = %+v", rec.Code, resp)
	}

	rec = postOrganize(t, s, map[string]string{"competitionId": "   "}, []byte("zip"))
	if resp := decode(t, rec); rec.Code != http.StatusBadRequest || !strings.Contains(resp.Error, "Competition ID") {
		t.Errorf("no id: status = %d, resp = %+v", rec.Code, resp)
	}

	rec = postOrganize(t, s, map[string]string{"competitionId": "X"}, []byte("not a zip"))
	if resp := decode(t, rec); rec.Code != http.StatusUnprocessableEntity || resp.Error == "" || resp.NeedPassword {
		t.Errorf("bad zip: status = %d, resp = %+v", rec.Code, resp)
	}
	if s.latest != nil {
		t.Error("a failed run must not leave a download")
	}
}

func TestHandleOrganizeSuccess(t *testing.T) {
	var gotID string
	fakeWCA(t, func(w http.ResponseWriter, r *http.Request) {
		gotID = strings.Split(r.URL.Path, "/")[4]
		json.NewEncoder(w).Encode(testCompetition())
	})
	s := &server{}

	rec := postOrganize(t, s, map[string]string{"competitionId": "  TestOpen2026 "}, scrambleZip(t, "Test Open 2026"))
	resp := decode(t, rec)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, resp = %+v", rec.Code, resp)
	}
	if gotID != "TestOpen2026" {
		t.Errorf("competition id sent to WCA = %q, want it trimmed", gotID)
	}
	if resp.FileName != "Test Open 2026 - Sorted Scrambles.zip" {
		t.Errorf("fileName = %q", resp.FileName)
	}
	if resp.Result == nil || len(resp.Result.Events) != 1 {
		t.Fatalf("result = %+v", resp.Result)
	}
	if resp.Result.OutDir != "" || resp.Result.PasscodeFile != "" {
		t.Error("server paths should not be sent to the page")
	}
	if !strings.HasPrefix(resp.DownloadURL, "/api/download?token=") {
		t.Fatalf("downloadUrl = %q", resp.DownloadURL)
	}

	dl := httptest.NewRecorder()
	s.handleDownload(dl, httptest.NewRequest(http.MethodGet, resp.DownloadURL, nil))
	if dl.Code != http.StatusOK {
		t.Fatalf("download status = %d", dl.Code)
	}
	got := readZip(t, dl.Body.Bytes())
	want := map[string]string{
		"Main Venue/Main Room/2026-03-01/1_3x3x3_r1/3x3x3 Round 1 Scramble Set A.pdf": "pdf A",
		"sortedPasscode.txt": "2026-03-01\n3x3x3 Round1 Set(A): p333a\n",
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("download contents = %v, want %v", got, want)
	}
}

func TestHandleOrganizeCompetitionNotFound(t *testing.T) {
	fakeWCA(t, func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) })
	s := &server{}

	rec := postOrganize(t, s, map[string]string{"competitionId": "Nope2026"}, scrambleZip(t, "Test Open 2026"))
	resp := decode(t, rec)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(resp.Error, "Nope2026") || resp.NeedPassword {
		t.Errorf("status = %d, resp = %+v", rec.Code, resp)
	}
}

// ---- helpers ----

func postOrganize(t *testing.T, s *server, fields map[string]string, zipData []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for k, v := range fields {
		mw.WriteField(k, v)
	}
	if zipData != nil {
		fw, err := mw.CreateFormFile("zip", "scrambles.zip")
		if err != nil {
			t.Fatal(err)
		}
		fw.Write(zipData)
	}
	mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/organize", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	s.handleOrganize(rec, req)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) organizeResponse {
	t.Helper()
	var resp organizeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response is not JSON: %v: %q", err, rec.Body.String())
	}
	return resp
}

func testCompetition() organizer.WCACompetition {
	return organizer.WCACompetition{
		CompetitionName: "Test Open 2026",
		Schedule: organizer.Schedule{Venues: []organizer.Venue{{
			VenueName: "Main Venue", Timezone: "Asia/Bangkok",
			Rooms: []organizer.Room{{
				RoomName: "Main Room",
				Activities: []organizer.Activity{{
					ActivityCode:    "333-r1",
					StartTime:       time.Date(2026, 3, 1, 2, 0, 0, 0, time.UTC),
					ChildActivities: []organizer.Activity{{ActivityCode: "333-r1-g1"}},
				}},
			}},
		}}},
	}
}

// scrambleZip is a minimal unencrypted TNoodle zip with one 3x3x3 set.
func scrambleZip(t *testing.T, name string) []byte {
	t.Helper()
	display := zipFiles(t, map[string]string{"3x3x3 Round 1 Scramble Set A.pdf": "pdf A"})
	return zipFiles(t, map[string]string{
		name + "/" + name + " - Computer Display PDFs.zip":                   string(display),
		name + "/" + name + " - Computer Display PDF Passcodes - SECRET.txt": "3x3x3 Round 1 Scramble Set A: p333a\n",
	})
}

func zipFiles(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, data := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		io.WriteString(w, data)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func readZip(t *testing.T, data []byte) map[string]string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(rc)
		rc.Close()
		out[f.Name] = string(b)
	}
	return out
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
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

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
