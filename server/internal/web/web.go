// Package web serves the UI from ui/, built into dist/ and embedded in the
// binary.
package web

import (
	"bytes"
	"embed"
	"errors"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
)

//go:embed all:dist
var dist embed.FS

// Dist is the built UI. It holds only a placeholder until `make build` runs
// in ui/.
func Dist() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // the embed pattern guarantees the directory
	}
	return sub
}

const (
	notBuilt      = "The UI is not built into this binary. Run `make build` in ui/ and rebuild the server.\n"
	noIndexHeader = "noindex, nofollow, noarchive"
)

// Placeholders in index.html for the link preview tags, which need absolute
// URLs: the instance's public address and the address of the page itself.
var (
	originMark = []byte("__KUBIN_ORIGIN__")
	urlMark    = []byte("__KUBIN_URL__")
)

// safeURL holds what may be written into the HTML unescaped. A Host header
// can't carry quotes or angle brackets, but this doesn't rely on that.
var safeURL = regexp.MustCompile(`^https?://[A-Za-z0-9.:\[\]_-]+$`)

// Handler serves files from fsys. Paths without a file get index.html so
// the client-side router can handle them, except under /assets/, where a
// missing file is a 404. Hashed assets are cached for good; index.html is
// revalidated on every load so a new release shows up. origin gives the
// public address for a request, filled into index.html's preview tags; an
// address it can't vouch for leaves them relative.
func Handler(fsys fs.FS, origin func(*http.Request) string) http.Handler {
	index, err := fs.ReadFile(fsys, "index.html")
	if err != nil {
		index = nil
	}
	started := time.Now()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name == "s" || strings.HasPrefix(name, "s/") {
			w.Header().Set("X-Robots-Tag", noIndexHeader)
			w.Header().Set("Referrer-Policy", "no-referrer")
		}

		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if name != "" && name != "index.html" {
			if st, err := fs.Stat(fsys, name); err == nil && !st.IsDir() {
				if strings.HasPrefix(name, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				http.ServeFileFS(w, r, fsys, name)
				return
			} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}
			if strings.HasPrefix(name, "assets/") {
				http.NotFound(w, r)
				return
			}
		}

		if index == nil {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(notBuilt))
			return
		}
		base := origin(r)
		if !safeURL.MatchString(base) {
			base = ""
		}
		page := bytes.ReplaceAll(index, originMark, []byte(base))
		page = bytes.ReplaceAll(page, urlMark, []byte(base+(&url.URL{Path: "/" + name}).EscapedPath()))
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeContent(w, r, "index.html", started, bytes.NewReader(page))
	})
}
