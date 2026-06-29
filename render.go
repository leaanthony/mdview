package main

import (
	"bytes"
	"fmt"
	"sync"

	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/yuin/goldmark"
	highlighting "github.com/yuin/goldmark-highlighting/v2"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	gmhtml "github.com/yuin/goldmark/renderer/html"
)

// md is the shared Markdown renderer. It emits class-based syntax highlighting
// (rather than inline styles) so that the colours come from the active theme's
// stylesheet and switching themes restyles code with no re-render.
//
// Raw HTML in documents is left escaped (Chroma/goldmark defaults) so that
// viewing an untrusted markdown file cannot inject active content.
var md = goldmark.New(
	goldmark.WithExtensions(
		extension.GFM,
		extension.Footnote,
		highlighting.NewHighlighting(
			highlighting.WithFormatOptions(
				chromahtml.WithClasses(true),
			),
		),
	),
	goldmark.WithParserOptions(
		parser.WithAutoHeadingID(),
	),
	goldmark.WithRendererOptions(
		gmhtml.WithHardWraps(),
	),
)

// renderMarkdown converts a markdown source document to an HTML fragment.
func renderMarkdown(source []byte) (string, error) {
	var buf bytes.Buffer
	if err := md.Convert(source, &buf); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// chromaCSSCache memoises the generated highlight CSS per Chroma style name.
var (
	chromaCSSCache = map[string]string{}
	chromaCSSMu    sync.Mutex
)

// chromaCSS returns the class-based highlight CSS for a Chroma style, scoped to
// the `.chroma` wrapper that goldmark-highlighting emits.
func chromaCSS(styleName string) string {
	chromaCSSMu.Lock()
	defer chromaCSSMu.Unlock()
	if css, ok := chromaCSSCache[styleName]; ok {
		return css
	}
	style := styles.Get(styleName) // returns fallback style if unknown, never nil
	formatter := chromahtml.New(chromahtml.WithClasses(true))
	var buf bytes.Buffer
	if err := formatter.WriteCSS(&buf, style); err != nil {
		buf.Reset()
	}
	css := buf.String()
	chromaCSSCache[styleName] = css
	return css
}

// themeCSS builds the full stylesheet for a theme: the CSS custom properties
// consumed by the structural stylesheet, followed by the Chroma highlight rules.
func themeCSS(t Theme) string {
	var buf bytes.Buffer
	buf.WriteString(":root {\n")
	// Emit variables in a stable order so the output is deterministic.
	for _, k := range varOrder {
		if v, ok := t.Vars[k]; ok {
			fmt.Fprintf(&buf, "  --%s: %s;\n", k, v)
		}
	}
	buf.WriteString("  color-scheme: ")
	if t.Dark {
		buf.WriteString("dark;\n")
	} else {
		buf.WriteString("light;\n")
	}
	buf.WriteString("}\n\n")
	buf.WriteString(chromaCSS(t.ChromaStyle))
	return buf.String()
}

// varOrder fixes the emission order of theme variables.
var varOrder = []string{
	"mdv-bg", "mdv-fg", "mdv-muted", "mdv-link", "mdv-border",
	"mdv-code-bg", "mdv-code-fg", "mdv-quote-fg", "mdv-quote-border",
	"mdv-stripe", "mdv-selection",
}
