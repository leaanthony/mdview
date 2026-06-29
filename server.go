package main

import (
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// assetPrefix namespaces mdview's own assets so they cannot collide with files
// referenced relatively by the markdown document (e.g. images).
const assetPrefix = "/_mdview/"

// Server renders the current markdown document and serves the viewer's assets,
// theme stylesheets and any sibling files the document links to.
type Server struct {
	mu      sync.RWMutex
	docPath string // absolute path to the markdown file
	docDir  string // directory containing the document, for relative assets

	initial string // initial theme id
	forced  bool   // whether the theme was pinned via --theme

	tmpl   *template.Template
	static fs.FS // embedded frontend assets
}

// NewServer creates a Server for the given document and initial theme.
func NewServer(assets fs.FS, docPath, initial string, forced bool) (*Server, error) {
	static, err := fs.Sub(assets, "frontend")
	if err != nil {
		return nil, err
	}
	tmpl, err := template.ParseFS(static, "index.html")
	if err != nil {
		return nil, err
	}
	s := &Server{initial: initial, forced: forced, tmpl: tmpl, static: static}
	s.SetDoc(docPath)
	return s, nil
}

// SetDoc points the server at a new document. Safe to call while serving.
func (s *Server) SetDoc(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.docPath = path
	s.docDir = filepath.Dir(path)
}

// DocTitle returns the base name of the current document.
func (s *Server) DocTitle() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.docPath == "" {
		return "mdview"
	}
	return filepath.Base(s.docPath)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	switch {
	case path == "/" || path == "/index.html":
		s.renderPage(w)
	case strings.HasPrefix(path, assetPrefix+"themes/"):
		s.serveTheme(w, strings.TrimPrefix(path, assetPrefix+"themes/"))
	case strings.HasPrefix(path, assetPrefix):
		s.serveStatic(w, r, strings.TrimPrefix(path, assetPrefix))
	default:
		s.serveDocAsset(w, r, path)
	}
}

type pageData struct {
	Title   string
	Content template.HTML
	Themes  []Theme
	Initial string
	Forced  bool
}

func (s *Server) renderPage(w http.ResponseWriter) {
	s.mu.RLock()
	docPath := s.docPath
	s.mu.RUnlock()

	var content template.HTML
	if docPath == "" {
		content = welcomeHTML
	} else if src, err := os.ReadFile(docPath); err != nil {
		content = errorHTML(err)
	} else if html, err := renderMarkdown(src); err != nil {
		content = errorHTML(err)
	} else {
		content = template.HTML(html) //nolint:gosec // markdown is rendered with raw HTML escaped
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data := pageData{
		Title:   s.DocTitle(),
		Content: content,
		Themes:  Themes,
		Initial: s.initial,
		Forced:  s.forced,
	}
	if err := s.tmpl.Execute(w, data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func (s *Server) serveTheme(w http.ResponseWriter, name string) {
	id := strings.TrimSuffix(name, ".css")
	t, ok := themeByID[id]
	if !ok {
		http.NotFound(w, &http.Request{})
		return
	}
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	_, _ = w.Write([]byte(themeCSS(t)))
}

func (s *Server) serveStatic(w http.ResponseWriter, r *http.Request, name string) {
	if name == "" || name == "index.html" {
		http.NotFound(w, r)
		return
	}
	http.ServeFileFS(w, r, s.static, name)
}

// serveDocAsset serves a file referenced relatively by the document (such as an
// image), confined to the document's directory.
func (s *Server) serveDocAsset(w http.ResponseWriter, r *http.Request, urlPath string) {
	s.mu.RLock()
	docDir := s.docDir
	s.mu.RUnlock()
	if docDir == "" {
		http.NotFound(w, r)
		return
	}
	clean := filepath.Clean("/" + strings.TrimPrefix(urlPath, "/"))
	full := filepath.Join(docDir, clean)
	// Guard against path traversal outside the document directory.
	if rel, err := filepath.Rel(docDir, full); err != nil || strings.HasPrefix(rel, "..") {
		http.NotFound(w, r)
		return
	}
	if fi, err := os.Stat(full); err != nil || fi.IsDir() {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, full)
}

var welcomeHTML = template.HTML(`<h1>mdview</h1><p class="mdv-hint">Open a markdown file to get started:</p><pre class="chroma"><code>mdview README.md</code></pre>`)

func errorHTML(err error) template.HTML {
	return template.HTML(fmt.Sprintf(`<h1>Unable to open file</h1><p class="mdv-error">%s</p>`, template.HTMLEscapeString(err.Error())))
}
