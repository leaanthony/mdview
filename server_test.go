package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleDoc = "# Title\n\nSome **bold** text and a [link](https://example.com).\n\n" +
	"```go\nfunc main() {}\n```\n\n" +
	"| A | B |\n|---|---|\n| 1 | 2 |\n\n- [ ] todo\n- [x] done\n"

func newTestServer(t *testing.T, doc string) (*Server, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "doc.md")
	if err := os.WriteFile(path, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	srv, err := NewServer(assets, path, DefaultTheme, false)
	if err != nil {
		t.Fatal(err)
	}
	return srv, dir
}

func get(t *testing.T, srv *Server, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestRenderMarkdown(t *testing.T) {
	html, err := renderMarkdown([]byte(sampleDoc))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"<h1", "<strong>bold</strong>", `class="chroma"`, "<table>", "checkbox"} {
		if !strings.Contains(html, want) {
			t.Errorf("rendered HTML missing %q", want)
		}
	}
	// Raw HTML must stay escaped so untrusted files cannot inject markup.
	if html2, _ := renderMarkdown([]byte("<script>alert(1)</script>")); strings.Contains(html2, "<script>") {
		t.Errorf("raw HTML was not escaped: %q", html2)
	}
}

func TestThemeCSSForEveryTheme(t *testing.T) {
	for _, th := range Themes {
		css := themeCSS(th)
		if !strings.Contains(css, ":root {") {
			t.Errorf("theme %s: missing :root block", th.ID)
		}
		if !strings.Contains(css, "--mdv-bg:") {
			t.Errorf("theme %s: missing --mdv-bg variable", th.ID)
		}
		if !strings.Contains(css, ".chroma") {
			t.Errorf("theme %s: missing chroma highlight rules", th.ID)
		}
	}
}

func TestServePage(t *testing.T) {
	srv, _ := newTestServer(t, sampleDoc)
	rec := get(t, srv, "/")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "<title>doc.md</title>") {
		t.Error("page title not set from filename")
	}
	if !strings.Contains(body, "mdv-theme-select") {
		t.Error("theme selector missing")
	}
	if !strings.Contains(body, "<strong>bold</strong>") {
		t.Error("rendered content missing from page")
	}
}

func TestServeTheme(t *testing.T) {
	srv, _ := newTestServer(t, sampleDoc)
	rec := get(t, srv, "/_mdview/themes/github-dark.css")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/css") {
		t.Errorf("content-type = %q", ct)
	}
	if !strings.Contains(rec.Body.String(), "#0d1117") {
		t.Error("github-dark background colour missing from theme css")
	}

	if get(t, srv, "/_mdview/themes/nonexistent.css").Code != http.StatusNotFound {
		t.Error("unknown theme should 404")
	}
}

func TestServeStaticAssets(t *testing.T) {
	srv, _ := newTestServer(t, sampleDoc)
	for _, p := range []string{"/_mdview/app.css", "/_mdview/app.js"} {
		if rec := get(t, srv, p); rec.Code != http.StatusOK {
			t.Errorf("%s status = %d", p, rec.Code)
		}
	}
}

func TestServeDocAsset(t *testing.T) {
	srv, dir := newTestServer(t, sampleDoc)
	if err := os.WriteFile(filepath.Join(dir, "pic.png"), []byte("PNG"), 0o644); err != nil {
		t.Fatal(err)
	}
	if rec := get(t, srv, "/pic.png"); rec.Code != http.StatusOK || rec.Body.String() != "PNG" {
		t.Errorf("doc asset not served: status=%d body=%q", rec.Code, rec.Body.String())
	}
	// Path traversal outside the document directory must be refused.
	if rec := get(t, srv, "/../../etc/hosts"); rec.Code != http.StatusNotFound {
		t.Errorf("traversal not blocked: status=%d", rec.Code)
	}
}
