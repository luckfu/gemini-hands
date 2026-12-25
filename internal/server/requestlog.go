package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/luckfu/gemini-hands/internal/config"
)

const (
	requestLogName     = "requests.log"
	requestLogBackup   = "requests.log.1"
	defaultLogMaxBytes = 5 << 20
)

// statusCapture records the response status and a small prefix of the body
// for diagnostics without altering what the client receives.
type statusCapture struct {
	http.ResponseWriter
	status int
	buf    bytes.Buffer
}

func (w *statusCapture) WriteHeader(code int) {
	if w.status == 0 {
		w.status = code
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusCapture) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	if w.buf.Len() < 4096 {
		w.buf.Write(p)
	}
	return w.ResponseWriter.Write(p)
}

// Flush forwards streaming (SSE) responses without buffering them.
func (w *statusCapture) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (w *statusCapture) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

type requestLogSink struct {
	mu       sync.Mutex
	file     *os.File
	path     string
	size     int64
	maxBytes int64
}

var defaultRequestLog = &requestLogSink{maxBytes: defaultLogMaxBytes}

func requestLogDisabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("GEMINI_HANDS_REQUEST_LOG"))) {
	case "0", "false", "off", "no":
		return true
	default:
		return false
	}
}

func logSafe(s string) string {
	if s == "" {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			fmt.Fprintf(&b, "\\x%02x", s[i])
			i++
			continue
		}
		switch r {
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 || r == 0x7f {
				fmt.Fprintf(&b, "\\x%02x", r)
			} else {
				b.WriteRune(r)
			}
		}
		i += size
	}
	return b.String()
}

func (s *requestLogSink) writeLine(line string) {
	if requestLogDisabled() {
		return
	}
	dir := config.Dir()
	path := filepath.Join(dir, requestLogName)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.maxBytes <= 0 {
		s.maxBytes = defaultLogMaxBytes
	}
	if err := s.ensureOpenLocked(path); err != nil {
		return
	}
	payload := line + "\n"
	if s.size > 0 && s.size+int64(len(payload)) > s.maxBytes {
		s.rotateLocked()
		if err := s.ensureOpenLocked(path); err != nil {
			return
		}
	}
	n, err := s.file.WriteString(payload)
	if err != nil {
		s.closeLocked()
		return
	}
	s.size += int64(n)
}

func (s *requestLogSink) ensureOpenLocked(path string) error {
	if s.file != nil && s.path == path {
		return nil
	}
	s.closeLocked()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return err
	}
	s.file = f
	s.path = path
	s.size = info.Size()
	return nil
}

func (s *requestLogSink) rotateLocked() {
	s.closeLocked()
	if s.path == "" {
		return
	}
	backup := filepath.Join(filepath.Dir(s.path), requestLogBackup)
	_ = os.Remove(backup)
	_ = os.Rename(s.path, backup)
	s.size = 0
}

func (s *requestLogSink) closeLocked() {
	if s.file != nil {
		_ = s.file.Close()
		s.file = nil
	}
}

// withRequestLog logs one line per HTTP request for remote mode, to stdout and
// to ~/.gemini-hands/requests.log. Secrets (tokens, passwords, codes) are never
// logged; only the auth scheme, status, and OAuth error codes are included.
func withRequestLog(next http.Handler) http.Handler {
	return withRequestLogSink(next, defaultRequestLog)
}

func withRequestLogSink(next http.Handler, sink *requestLogSink) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		cap := &statusCapture{ResponseWriter: w}
		authFlag := "none"
		if h := r.Header.Get("Authorization"); h != "" {
			switch {
			case strings.HasPrefix(h, "Bearer "):
				authFlag = "bearer"
			case strings.HasPrefix(h, "Basic "):
				authFlag = "basic"
			default:
				authFlag = "other"
			}
		}
		q := r.URL.Query()
		extra := ""
		if client := q.Get("client_id"); client != "" {
			extra += " client=" + logSafe(client)
		}
		if errParam := q.Get("error"); errParam != "" {
			extra += " err=" + logSafe(errParam)
		}
		// For OAuth endpoints, peek the form/JSON body for key fields (no secrets).
		if r.Method == http.MethodPost && (r.URL.Path == "/token" || r.URL.Path == "/register" || r.URL.Path == "/oauth/approve") {
			if body, err := io.ReadAll(io.LimitReader(r.Body, 64*1024)); err == nil {
				r.Body = io.NopCloser(bytes.NewReader(body))
				vals, _ := url.ParseQuery(string(body))
				get := func(k string) string {
					if v := vals.Get(k); v != "" {
						return v
					}
					var m map[string]any
					if json.Unmarshal(body, &m) == nil {
						if s, ok := m[k].(string); ok {
							return s
						}
					}
					return ""
				}
				if gt := get("grant_type"); gt != "" {
					extra += " grant=" + logSafe(gt)
				}
				if cid := get("client_id"); cid != "" {
					extra += " cid=" + logSafe(cid)
				}
				if ru := get("redirect_uri"); ru != "" {
					extra += " redirect=" + logSafe(ru)
				}
			}
		}
		next.ServeHTTP(cap, r)
		status := cap.status
		if status == 0 {
			status = http.StatusOK
		}
		line := fmt.Sprintf("[HTTP] %s %s %s -> %d (%s) auth=%s%s",
			start.Format("15:04:05.000"), logSafe(r.Method), logSafe(r.URL.Path), status,
			time.Since(start).Round(time.Microsecond), authFlag, extra)
		if status >= 300 && status < 400 {
			if loc := cap.Header().Get("Location"); loc != "" {
				if u, err := url.Parse(loc); err == nil {
					keys := make([]string, 0)
					for k := range u.Query() {
						keys = append(keys, k)
					}
					line += " loc=" + logSafe(u.Scheme+"://"+u.Host+u.Path+"?["+strings.Join(keys, ",")+"]")
				} else {
					line += " loc=" + logSafe(loc)
				}
			}
		}
		if status >= 400 {
			body := cap.buf.String()
			if i := strings.Index(body, `"error"`); i >= 0 {
				end := i + 60
				if end > len(body) {
					end = len(body)
				}
				line += " resp=" + logSafe(body[i:end])
			}
		}
		fmt.Println(line)
		if sink != nil {
			sink.writeLine(line)
		}
	})
}
