package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func serve(h http.Handler, method, path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestHandler(t *testing.T) {
	h := Handler(fstest.MapFS{
		"index.html":      {Data: []byte("<html>app</html>")},
		"logo.png":        {Data: []byte("png")},
		"assets/app-1.js": {Data: []byte("js")},
		"assets/nested/x": {Data: []byte("x")},
	}, noOrigin)
	for _, tt := range []struct {
		path, body, cache string
		status            int
	}{
		{"/", "<html>app</html>", "no-cache", 200},
		{"/index.html", "<html>app</html>", "no-cache", 200},
		{"/s/abc", "<html>app</html>", "no-cache", 200},
		{"/s/abc/pods/default/web", "<html>app</html>", "no-cache", 200},
		{"/logo.png", "png", "", 200},
		{"/assets/app-1.js", "js", "public, max-age=31536000, immutable", 200},
		{"/assets/old-0.js", "", "", 404},
		{"/assets/nested", "", "", 404},
		{"/../../etc/passwd", "<html>app</html>", "no-cache", 200},
	} {
		rec := serve(h, http.MethodGet, tt.path)
		if rec.Code != tt.status {
			t.Errorf("%s: status %d, want %d", tt.path, rec.Code, tt.status)
			continue
		}
		if tt.body != "" && rec.Body.String() != tt.body {
			t.Errorf("%s: body %q, want %q", tt.path, rec.Body.String(), tt.body)
		}
		if got := rec.Header().Get("Cache-Control"); got != tt.cache {
			t.Errorf("%s: Cache-Control %q, want %q", tt.path, got, tt.cache)
		}
	}

	if rec := serve(h, http.MethodPost, "/"); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST /: got %d, want 405", rec.Code)
	}
}

func TestHandlerWithoutBuiltUI(t *testing.T) {
	h := Handler(fstest.MapFS{".gitkeep": {}}, noOrigin)
	rec := serve(h, http.MethodGet, "/s/abc")
	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "make build") {
		t.Errorf("got %d %q, want 503 with build instructions", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("X-Robots-Tag"); got != noIndexHeader {
		t.Errorf("/s/abc without built UI: X-Robots-Tag %q, want %q", got, noIndexHeader)
	}
	if got := rec.Header().Get("Referrer-Policy"); got != "no-referrer" {
		t.Errorf("/s/abc without built UI: Referrer-Policy %q, want no-referrer", got)
	}
}

func TestHandlerRobotsAndReferrerHeaders(t *testing.T) {
	h := Handler(fstest.MapFS{
		"index.html":      {Data: []byte("<html>app</html>")},
		"icon.svg":        {Data: []byte("<svg/>")},
		"assets/app-1.js": {Data: []byte("js")},
	}, noOrigin)

	for _, tt := range []struct {
		path         string
		wantNoIndex  bool
		wantReferrer string
	}{
		{"/", false, ""},
		{"/index.html", false, ""},
		{"/icon.svg", false, ""},
		{"/assets/app-1.js", false, ""},
		{"/s-other", false, ""},
		{"/s", true, "no-referrer"},
		{"/s/abc", true, "no-referrer"},
		{"/s/abc/pods/default/web", true, "no-referrer"},
	} {
		rec := serve(h, http.MethodGet, tt.path)
		wantRobots := ""
		if tt.wantNoIndex {
			wantRobots = noIndexHeader
		}
		if got := rec.Header().Get("X-Robots-Tag"); got != wantRobots {
			t.Errorf("%s: X-Robots-Tag %q, want %q", tt.path, got, wantRobots)
		}
		if got := rec.Header().Get("Referrer-Policy"); got != tt.wantReferrer {
			t.Errorf("%s: Referrer-Policy %q, want %q", tt.path, got, tt.wantReferrer)
		}
	}
}

func noOrigin(*http.Request) string { return "" }

func TestHandlerFillsPreviewURLs(t *testing.T) {
	page := `<meta property="og:url" content="__KUBIN_URL__">` +
		`<meta property="og:image" content="__KUBIN_ORIGIN__/og.png">`
	fsys := fstest.MapFS{"index.html": {Data: []byte(page)}}
	for _, tt := range []struct {
		name, origin, path, want string
	}{
		{"home", "https://kubin.example.com", "/",
			`<meta property="og:url" content="https://kubin.example.com/">` +
				`<meta property="og:image" content="https://kubin.example.com/og.png">`},
		{"snapshot", "http://localhost:8080", "/s/abc",
			`<meta property="og:url" content="http://localhost:8080/s/abc">` +
				`<meta property="og:image" content="http://localhost:8080/og.png">`},
		{"escaped path", "https://k.example", "/s/a%22b",
			`<meta property="og:url" content="https://k.example/s/a%22b">` +
				`<meta property="og:image" content="https://k.example/og.png">`},
		{"unsafe origin", `https://evil"><script>`, "/s/abc",
			`<meta property="og:url" content="/s/abc">` +
				`<meta property="og:image" content="/og.png">`},
	} {
		h := Handler(fsys, func(*http.Request) string { return tt.origin })
		rec := serve(h, http.MethodGet, tt.path)
		if got := rec.Body.String(); got != tt.want {
			t.Errorf("%s: got %s, want %s", tt.name, got, tt.want)
		}
	}
}
