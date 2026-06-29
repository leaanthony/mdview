package main

import "github.com/wailsapp/wails/v3/pkg/application"

// Theme describes a single colour scheme. Each theme pairs a set of CSS custom
// properties (consumed by the structural stylesheet in frontend/app.css) with a
// Chroma highlighting style, so prose and code always match.
type Theme struct {
	ID          string            // stable identifier, used in the UI and --theme flag
	Name        string            // human friendly display name
	Dark        bool              // whether this is a dark theme
	ChromaStyle string            // name of the Chroma style used for code blocks
	WindowBG    application.RGBA  // native window background, set before the page paints
	Vars        map[string]string // CSS custom properties (without the leading --)
}

// DefaultTheme is used when no --theme flag is given and the browser has no
// stored preference. The frontend may upgrade this to a dark theme if the OS
// reports a dark colour-scheme preference.
const DefaultTheme = "github-light"

// Themes is the ordered list of available themes.
var Themes = []Theme{
	{
		ID: "github-light", Name: "GitHub Light", ChromaStyle: "github",
		WindowBG: rgb(0xff, 0xff, 0xff),
		Vars: map[string]string{
			"mdv-bg": "#ffffff", "mdv-fg": "#1f2328", "mdv-muted": "#59636e",
			"mdv-link": "#0969da", "mdv-border": "#d1d9e0",
			"mdv-code-bg": "#f6f8fa", "mdv-code-fg": "#1f2328",
			"mdv-quote-fg": "#59636e", "mdv-quote-border": "#d1d9e0",
			"mdv-stripe": "#f6f8fa", "mdv-selection": "#b6e3ff",
		},
	},
	{
		ID: "github-dark", Name: "GitHub Dark", Dark: true, ChromaStyle: "github-dark",
		WindowBG: rgb(0x0d, 0x11, 0x17),
		Vars: map[string]string{
			"mdv-bg": "#0d1117", "mdv-fg": "#e6edf3", "mdv-muted": "#9198a1",
			"mdv-link": "#4493f8", "mdv-border": "#3d444d",
			"mdv-code-bg": "#161b22", "mdv-code-fg": "#e6edf3",
			"mdv-quote-fg": "#9198a1", "mdv-quote-border": "#3d444d",
			"mdv-stripe": "#161b22", "mdv-selection": "#2a4a7c",
		},
	},
	{
		ID: "dracula", Name: "Dracula", Dark: true, ChromaStyle: "dracula",
		WindowBG: rgb(0x28, 0x2a, 0x36),
		Vars: map[string]string{
			"mdv-bg": "#282a36", "mdv-fg": "#f8f8f2", "mdv-muted": "#9ca0b0",
			"mdv-link": "#8be9fd", "mdv-border": "#44475a",
			"mdv-code-bg": "#21222c", "mdv-code-fg": "#f8f8f2",
			"mdv-quote-fg": "#bd93f9", "mdv-quote-border": "#6272a4",
			"mdv-stripe": "#2d2f3b", "mdv-selection": "#44475a",
		},
	},
	{
		ID: "nord", Name: "Nord", Dark: true, ChromaStyle: "nord",
		WindowBG: rgb(0x2e, 0x34, 0x40),
		Vars: map[string]string{
			"mdv-bg": "#2e3440", "mdv-fg": "#d8dee9", "mdv-muted": "#8a93a5",
			"mdv-link": "#88c0d0", "mdv-border": "#434c5e",
			"mdv-code-bg": "#3b4252", "mdv-code-fg": "#eceff4",
			"mdv-quote-fg": "#a3aebf", "mdv-quote-border": "#4c566a",
			"mdv-stripe": "#353b49", "mdv-selection": "#434c5e",
		},
	},
	{
		ID: "solarized-light", Name: "Solarized Light", ChromaStyle: "solarized-light",
		WindowBG: rgb(0xfd, 0xf6, 0xe3),
		Vars: map[string]string{
			"mdv-bg": "#fdf6e3", "mdv-fg": "#586e75", "mdv-muted": "#93a1a1",
			"mdv-link": "#268bd2", "mdv-border": "#eee8d5",
			"mdv-code-bg": "#eee8d5", "mdv-code-fg": "#586e75",
			"mdv-quote-fg": "#93a1a1", "mdv-quote-border": "#93a1a1",
			"mdv-stripe": "#eee8d5", "mdv-selection": "#eee8d5",
		},
	},
	{
		ID: "solarized-dark", Name: "Solarized Dark", Dark: true, ChromaStyle: "solarized-dark",
		WindowBG: rgb(0x00, 0x2b, 0x36),
		Vars: map[string]string{
			"mdv-bg": "#002b36", "mdv-fg": "#93a1a1", "mdv-muted": "#586e75",
			"mdv-link": "#268bd2", "mdv-border": "#073642",
			"mdv-code-bg": "#073642", "mdv-code-fg": "#93a1a1",
			"mdv-quote-fg": "#839496", "mdv-quote-border": "#586e75",
			"mdv-stripe": "#073642", "mdv-selection": "#073642",
		},
	},
}

// themeByID indexes Themes for quick lookup and validation.
var themeByID = func() map[string]Theme {
	m := make(map[string]Theme, len(Themes))
	for _, t := range Themes {
		m[t.ID] = t
	}
	return m
}()

func rgb(r, g, b uint8) application.RGBA {
	return application.RGBA{Red: r, Green: g, Blue: b, Alpha: 255}
}
