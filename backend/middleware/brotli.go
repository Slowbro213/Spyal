package middleware

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// BrotliStatic serves files from dir, preferring a pre-compressed ".br" sibling
// when the client accepts Brotli.
//
// The directory is resolved to an absolute path once, at wiring time, and every
// request is confined to it. The previous version compared a cleaned path
// against the raw PUBLIC_DIR string, which both rejected legitimate requests
// when the variable was written as "./public/" and, being a plain string
// prefix, would have accepted a sibling directory such as "publicevil".
func BrotliStatic(dir string) http.Handler {
	root, err := filepath.Abs(dir)
	if err != nil {
		log.Printf("static: cannot resolve %q: %v", dir, err)
		root = filepath.Clean(dir)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		path, ok := resolveUnder(root, r.URL.Path)
		if !ok {
			//nolint:gosec // G706: %q escapes newlines, so the path cannot forge log lines.
			// #nosec G706 -- %q escapes newlines, and the path was already rejected.
			log.Printf("static: rejected path outside root: %q", r.URL.Path)
			http.Error(w, "Invalid file name", http.StatusBadRequest)
			return
		}

		if strings.Contains(r.Header.Get("Accept-Encoding"), "br") {
			brPath := path + ".br"
			if _, err := os.Stat(brPath); err == nil {
				w.Header().Set("Content-Encoding", "br")
				w.Header().Set("Content-Type", detectMimeType(r.URL.Path))
				http.ServeFile(w, r, brPath)
				return
			}
		}

		if _, err := os.Stat(path); err == nil {
			http.ServeFile(w, r, path)
			return
		}

		http.NotFound(w, r)
	})
}

// resolveUnder joins an untrusted request path onto root and reports whether
// the result is still inside it. Rooting the path at "/" before cleaning it
// means any leading ".." segments are collapsed away rather than escaping.
func resolveUnder(root, urlPath string) (string, bool) {
	if strings.Contains(urlPath, "\x00") {
		return "", false
	}

	clean := filepath.Clean("/" + strings.TrimPrefix(urlPath, "/"))
	full := filepath.Join(root, clean)

	if full != root && !strings.HasPrefix(full, root+string(os.PathSeparator)) {
		return "", false
	}
	return full, true
}

func detectMimeType(path string) string {
	switch {
	case strings.HasSuffix(path, ".css"):
		return "text/css"
	case strings.HasSuffix(path, ".js"):
		return "application/javascript"
	case strings.HasSuffix(path, ".html"):
		return "text/html"
	default:
		return "application/octet-stream"
	}
}
