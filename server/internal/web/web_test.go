package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/3nd3r1/kubin/server/internal/store"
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
	}, Options{})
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
	h := Handler(fstest.MapFS{".gitkeep": {}}, Options{})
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
	}, Options{})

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
		h := Handler(fsys, Options{Origin: func(*http.Request) string { return tt.origin }})
		rec := serve(h, http.MethodGet, tt.path)
		if got := rec.Body.String(); got != tt.want {
			t.Errorf("%s: got %s, want %s", tt.name, got, tt.want)
		}
	}
}

type fakeSnapshots map[string]store.Snapshot

func (f fakeSnapshots) GetSnapshot(_ context.Context, id string) (store.Snapshot, error) {
	s, ok := f[id]
	if !ok {
		return store.Snapshot{}, store.ErrNotFound
	}
	return s, nil
}

func TestHandlerSnapshotTitle(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	future := now.Add(time.Hour)
	past := now.Add(-time.Minute)

	page := `<title>Kubin · Share a Kubernetes cluster as a link</title>` +
		`<meta property="og:title" content="Kubin · Share a Kubernetes cluster as a link" />` +
		`<meta name="twitter:title" content="Kubin · Share a Kubernetes cluster as a link" />`
	fsys := fstest.MapFS{"index.html": {Data: []byte(page)}}

	snaps := fakeSnapshots{
		"demo": {
			ID:        "demo",
			ExpiresAt: &future,
			Manifest:  []byte(`{"cluster":{"name":"kind-kubin-demo","context":"ctx"}}`),
		},
		"ctx-only": {
			ID:       "ctx-only",
			Manifest: []byte(`{"cluster":{"name":"","context":"prod-eu"}}`),
		},
		"expired": {
			ID:        "expired",
			ExpiresAt: &past,
			Manifest:  []byte(`{"cluster":{"name":"old-cluster"}}`),
		},
		"special": {
			ID:       "special",
			Manifest: []byte(`{"cluster":{"name":"prod \"a\" <script>&'</script>"}}`),
		},
	}

	h := Handler(fsys, Options{
		Snapshots: snaps,
		Now:       func() time.Time { return now },
	})

	generic := string(defaultTitle)
	for _, tt := range []struct {
		name, path, wantTitle string
	}{
		{"home", "/", generic},
		{"snapshot", "/s/demo", "kind-kubin-demo · Kubin snapshot"},
		{"nested snapshot route", "/s/demo/pods/default/web", "kind-kubin-demo · Kubin snapshot"},
		{"fallback to context", "/s/ctx-only", "prod-eu · Kubin snapshot"},
		{"unknown snapshot", "/s/missing", generic},
		{"expired snapshot", "/s/expired", generic},
		{"html escaped cluster name", "/s/special", "prod &#34;a&#34; &lt;script&gt;&amp;&#39;&lt;/script&gt; · Kubin snapshot"},
	} {
		rec := serve(h, http.MethodGet, tt.path)
		if rec.Code != http.StatusOK {
			t.Errorf("%s: status %d, want 200", tt.name, rec.Code)
			continue
		}
		want := `<title>` + tt.wantTitle + `</title>` +
			`<meta property="og:title" content="` + tt.wantTitle + `" />` +
			`<meta name="twitter:title" content="` + tt.wantTitle + `" />`
		if got := rec.Body.String(); got != want {
			t.Errorf("%s:\ngot:  %s\nwant: %s", tt.name, got, want)
		}
	}
}
