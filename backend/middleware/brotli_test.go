package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// serveDir builds a small tree and returns the handler plus the temp root.
// A secret file is placed *beside* the served directory so escape attempts have
// something real to reach for.
func serveDir(t *testing.T) (http.Handler, string) {
	t.Helper()

	base := t.TempDir()
	public := filepath.Join(base, "public")
	if err := os.MkdirAll(filepath.Join(public, "out"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(public, "out", "styles.css"), []byte("body{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "secret.txt"), []byte("top secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A sibling whose name starts with the served directory's name: a plain
	// string-prefix check would let this through.
	if err := os.MkdirAll(base+"/publicevil", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base+"/publicevil", "x.txt"), []byte("nope"), 0o644); err != nil {
		t.Fatal(err)
	}

	return BrotliStatic(public), base
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	// The route strips "/public/" before the handler sees the request.
	req := httptest.NewRequest(http.MethodGet, "http://example.test/"+path, nil)
	req.URL.Path = path
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestServesFilesInsideRoot(t *testing.T) {
	h, _ := serveDir(t)

	for _, p := range []string{"out/styles.css", "/out/styles.css", "./out/styles.css"} {
		rec := get(t, h, p)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %q = %d, want 200", p, rec.Code)
		}
		if rec.Body.String() != "body{}" {
			t.Errorf("GET %q body = %q", p, rec.Body.String())
		}
	}
}

func TestRejectsTraversalOutsideRoot(t *testing.T) {
	h, _ := serveDir(t)

	escapes := []string{
		"../secret.txt",
		"/../secret.txt",
		"out/../../secret.txt",
		"../../../../../../etc/passwd",
		"..%2fsecret.txt",
		"../publicevil/x.txt",
	}

	for _, p := range escapes {
		rec := get(t, h, p)
		if rec.Code == http.StatusOK {
			t.Errorf("GET %q = 200 and served %q, want it blocked", p, rec.Body.String())
		}
		if body := rec.Body.String(); body == "top secret" || body == "nope" {
			t.Errorf("GET %q leaked a file outside the root", p)
		}
	}
}

func TestMissingFileIsNotFound(t *testing.T) {
	h, _ := serveDir(t)

	if rec := get(t, h, "out/nope.css"); rec.Code != http.StatusNotFound {
		t.Errorf("missing file = %d, want 404", rec.Code)
	}
}

func TestRejectsNonReadMethods(t *testing.T) {
	h, _ := serveDir(t)

	req := httptest.NewRequest(http.MethodPost, "http://example.test/out/styles.css", nil)
	req.URL.Path = "out/styles.css"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST = %d, want 405", rec.Code)
	}
}

// The served root is resolved to an absolute path, so the textual form of the
// configured directory does not matter. "./public/" used to be rejected.
func TestRootFormDoesNotMatter(t *testing.T) {
	base := t.TempDir()
	public := filepath.Join(base, "public", "out")
	if err := os.MkdirAll(public, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(public, "main.js"), []byte("//js"), 0o644); err != nil {
		t.Fatal(err)
	}

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })
	if err := os.Chdir(base); err != nil {
		t.Fatal(err)
	}

	for _, form := range []string{"public/", "./public/", "./public", filepath.Join(base, "public")} {
		rec := get(t, BrotliStatic(form), "out/main.js")
		if rec.Code != http.StatusOK {
			t.Errorf("PUBLIC_DIR=%q -> %d, want 200", form, rec.Code)
		}
	}
}
