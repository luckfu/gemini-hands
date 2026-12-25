package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type flushRecorder struct {
	*httptest.ResponseRecorder
	flushed int
}

func (f *flushRecorder) Flush() { f.flushed++ }

func TestRequestLogRedactsSecretsAndEscapesNewlines(t *testing.T) {
	home := t.TempDir()
	t.Setenv("GEMINI_HANDS_HOME", home)
	t.Setenv("GEMINI_SPACE_HOME", "")
	t.Setenv("GEMINI_HANDS_REQUEST_LOG", "")

	sink := &requestLogSink{maxBytes: defaultLogMaxBytes}
	handler := withRequestLogSink(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			http.Redirect(w, r, "https://client.example/cb?code=secret-code&state=xyz", http.StatusFound)
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"invalid_client"}`))
	}), sink)

	req := httptest.NewRequest(http.MethodPost, "/token?client_id=abc%0a[HTTP]+injected&error=bad%0dline", strings.NewReader("grant_type=authorization_code&client_id=cid%0aevil&redirect_uri=https%3A%2F%2Fapp%2Fcb%0A&code=super-secret&password=hunter2"))
	req.Header.Set("Authorization", "Bearer super-secret-token")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	raw, err := os.ReadFile(filepath.Join(home, "requests.log"))
	if err != nil {
		t.Fatal(err)
	}
	line := string(raw)
	if strings.Contains(line, "super-secret") || strings.Contains(line, "hunter2") || strings.Contains(line, "secret-code") {
		t.Fatalf("secret leaked into log: %q", line)
	}
	if !strings.Contains(line, "auth=bearer") {
		t.Fatalf("expected auth scheme only: %q", line)
	}
	if strings.Count(strings.TrimSuffix(line, "\n"), "\n") != 0 {
		t.Fatalf("log injection created extra lines: %q", line)
	}
	if !strings.Contains(line, `\n`) {
		t.Fatalf("expected escaped newline in %q", line)
	}
}

func TestRequestLogUnparseableLocationEscapesControls(t *testing.T) {
	home := t.TempDir()
	t.Setenv("GEMINI_HANDS_HOME", home)
	t.Setenv("GEMINI_HANDS_REQUEST_LOG", "")
	sink := &requestLogSink{maxBytes: defaultLogMaxBytes}
	handler := withRequestLogSink(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "http://[::1\nInjected")
		w.WriteHeader(http.StatusFound)
	}), sink)
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/authorize", nil))
	raw, err := os.ReadFile(filepath.Join(home, "requests.log"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "\nInjected") {
		t.Fatalf("unparseable Location injected a newline: %q", raw)
	}
}

func TestRequestLogFlushPassthrough(t *testing.T) {
	t.Setenv("GEMINI_HANDS_HOME", t.TempDir())
	t.Setenv("GEMINI_HANDS_REQUEST_LOG", "0")
	sink := &requestLogSink{maxBytes: defaultLogMaxBytes}
	handler := withRequestLogSink(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Fatal("statusCapture must implement http.Flusher")
		}
		_, _ = w.Write([]byte("chunk"))
		flusher.Flush()
	}), sink)
	rec := &flushRecorder{ResponseRecorder: httptest.NewRecorder()}
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/mcp", nil))
	if rec.flushed != 1 {
		t.Fatalf("Flush calls = %d", rec.flushed)
	}
	if rec.Body.String() != "chunk" {
		t.Fatalf("body %q", rec.Body.String())
	}
}

func TestRequestLogRotatesAndHonorsToggle(t *testing.T) {
	home := t.TempDir()
	t.Setenv("GEMINI_HANDS_HOME", home)
	t.Setenv("GEMINI_HANDS_REQUEST_LOG", "")
	sink := &requestLogSink{maxBytes: 80}
	handler := withRequestLogSink(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}), sink)
	for i := 0; i < 8; i++ {
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/healthz", nil))
	}
	if _, err := os.Stat(filepath.Join(home, "requests.log.1")); err != nil {
		t.Fatalf("expected rotated backup: %v", err)
	}

	t.Setenv("GEMINI_HANDS_REQUEST_LOG", "0")
	disabledHome := t.TempDir()
	t.Setenv("GEMINI_HANDS_HOME", disabledHome)
	disabled := &requestLogSink{maxBytes: defaultLogMaxBytes}
	withRequestLogSink(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), disabled).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if _, err := os.Stat(filepath.Join(disabledHome, "requests.log")); !os.IsNotExist(err) {
		t.Fatalf("toggle should skip file logging, stat err=%v", err)
	}
}

func TestLogSafeEscapesControls(t *testing.T) {
	got := logSafe("a\nb\rc\td\x00e")
	if got != `a\nb\rc\td\x00e` {
		t.Fatalf("got %q", got)
	}
}
