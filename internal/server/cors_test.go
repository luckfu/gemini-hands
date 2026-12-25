package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/luckfu/gemini-hands/internal/runtime"
)

func TestLocalMCPOmitsCORS(t *testing.T) {
	root := t.TempDir()
	handler := Handler(runtime.New(1000, root), "127.0.0.1", 7676)

	opt := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/mcp", nil)
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("Access-Control-Request-Method", "POST")
	handler.ServeHTTP(opt, req)
	if got := opt.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("local OPTIONS exposed CORS origin %q", got)
	}

	post := httptest.NewRecorder()
	preq := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{}`))
	preq.Header.Set("Origin", "https://evil.example")
	handler.ServeHTTP(post, preq)
	if got := post.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("local POST exposed CORS origin %q", got)
	}
}

func TestRemoteMCPCORSPreflightAndExposedHeaders(t *testing.T) {
	t.Setenv("GEMINI_HANDS_HOME", t.TempDir())
	t.Setenv("GEMINI_SPACE_HOME", "")
	t.Setenv("GEMINI_HANDS_REQUEST_LOG", "0")
	root := t.TempDir()
	handler := HandlerWith(runtime.New(1000, root), Options{
		Connect: "public", PublicBase: "https://space.example", ListenHost: "0.0.0.0",
		ListenPort: 8765, OwnerToken: "pw", Workspace: root,
	})

	opt := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/mcp", nil)
	req.Header.Set("Origin", "https://gemini.google.com")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "Authorization, Mcp-Session-Id, Last-Event-ID")
	handler.ServeHTTP(opt, req)
	if opt.Code != http.StatusNoContent {
		t.Fatalf("OPTIONS status %d", opt.Code)
	}
	if opt.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("Allow-Origin %q", opt.Header().Get("Access-Control-Allow-Origin"))
	}
	allowHeaders := opt.Header().Get("Access-Control-Allow-Headers")
	for _, want := range []string{"Mcp-Session-Id", "Last-Event-ID", "Authorization", "MCP-Protocol-Version"} {
		if !strings.Contains(allowHeaders, want) {
			t.Fatalf("Allow-Headers %q missing %s", allowHeaders, want)
		}
	}
	expose := opt.Header().Get("Access-Control-Expose-Headers")
	if !strings.Contains(expose, "Mcp-Session-Id") || !strings.Contains(expose, "WWW-Authenticate") {
		t.Fatalf("Expose-Headers %q", expose)
	}

	unauth := httptest.NewRecorder()
	handler.ServeHTTP(unauth, httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{}`)))
	if unauth.Code != http.StatusUnauthorized {
		t.Fatalf("unauth status %d", unauth.Code)
	}
	if unauth.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatal("remote 401 missing CORS")
	}
	if !strings.Contains(unauth.Header().Get("Access-Control-Expose-Headers"), "WWW-Authenticate") {
		t.Fatal("remote 401 must expose WWW-Authenticate")
	}
}

func TestRootProbeReadOnlyMethods(t *testing.T) {
	t.Setenv("GEMINI_HANDS_HOME", t.TempDir())
	t.Setenv("GEMINI_SPACE_HOME", "")
	t.Setenv("GEMINI_HANDS_REQUEST_LOG", "0")
	root := t.TempDir()
	handler := HandlerWith(runtime.New(1000, root), Options{
		Connect: "public", PublicBase: "https://space.example", ListenHost: "0.0.0.0",
		ListenPort: 8765, OwnerToken: "pw", Workspace: root,
	})

	get := httptest.NewRecorder()
	handler.ServeHTTP(get, httptest.NewRequest(http.MethodGet, "/", nil))
	if get.Code != http.StatusOK || !strings.Contains(get.Body.String(), "gemini-hands MCP is running") {
		t.Fatalf("GET / %d %q", get.Code, get.Body.String())
	}

	head := httptest.NewRecorder()
	handler.ServeHTTP(head, httptest.NewRequest(http.MethodHead, "/", nil))
	if head.Code != http.StatusOK {
		t.Fatalf("HEAD / %d", head.Code)
	}

	post := httptest.NewRecorder()
	handler.ServeHTTP(post, httptest.NewRequest(http.MethodPost, "/", strings.NewReader("probe")))
	if post.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST / status %d body %q", post.Code, post.Body.String())
	}
}
