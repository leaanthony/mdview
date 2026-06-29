// Command mdview is a minimal markdown viewer. It opens a markdown file in a
// native window and lets you swap between colour themes. That's it.
//
// Usage:
//
//	mdview [flags] <file.md>
//
// It can also be registered as the system's default markdown viewer; a packaged
// build associates itself with .md and .markdown files.
package main

import (
	"embed"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// all: ensures every file under frontend (including index.html) is embedded.
//
//go:embed all:frontend
var assets embed.FS

const version = "0.1.0"

func main() {
	flag.Usage = usage
	themeFlag := flag.String("theme", "", "initial theme id (see --list-themes)")
	flag.StringVar(themeFlag, "t", "", "initial theme id (shorthand)")
	listThemes := flag.Bool("list-themes", false, "list available themes and exit")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.BoolVar(showVersion, "v", false, "print version (shorthand)")
	flag.Parse()

	switch {
	case *showVersion:
		fmt.Println("mdview", version)
		return
	case *listThemes:
		for _, t := range Themes {
			fmt.Printf("  %-16s %s\n", t.ID, t.Name)
		}
		return
	}

	initialTheme := DefaultTheme
	forced := false
	if *themeFlag != "" {
		if _, ok := themeByID[*themeFlag]; !ok {
			fmt.Fprintf(os.Stderr, "mdview: unknown theme %q (try --list-themes)\n", *themeFlag)
			os.Exit(1)
		}
		initialTheme = *themeFlag
		forced = true
	}

	// Resolve the document. With no argument we still start the GUI when launched
	// from a bundle (double-click / file association); from a terminal we print
	// usage instead.
	docPath := ""
	if args := flag.Args(); len(args) > 0 {
		p, err := filepath.Abs(args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, "mdview:", err)
			os.Exit(1)
		}
		if fi, err := os.Stat(p); err != nil || fi.IsDir() {
			fmt.Fprintf(os.Stderr, "mdview: cannot open %q: no such file\n", args[0])
			os.Exit(1)
		}
		docPath = p
	} else if !launchedAsGUI() {
		usage()
		os.Exit(1)
	}

	srv, err := NewServer(assets, docPath, initialTheme, forced)
	if err != nil {
		fmt.Fprintln(os.Stderr, "mdview:", err)
		os.Exit(1)
	}

	app := application.New(application.Options{
		Name:        "mdview",
		Description: "A minimal markdown viewer",
		Assets:      application.AssetOptions{Handler: srv},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		FileAssociations: []string{".md", ".markdown"},
	})

	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            srv.DocTitle(),
		Width:            900,
		Height:           820,
		MinWidth:         420,
		MinHeight:        320,
		URL:              "/",
		BackgroundColour: themeByID[initialTheme].WindowBG,
		Mac: application.MacWindow{
			TitleBar:                application.MacTitleBarHiddenInset,
			InvisibleTitleBarHeight: 36,
		},
	})

	// Open files handed to us by the OS (file association / "open with").
	app.Event.OnApplicationEvent(events.Common.ApplicationOpenedWithFile, func(e *application.ApplicationEvent) {
		filename := e.Context().Filename()
		if filename == "" {
			return
		}
		if p, err := filepath.Abs(filename); err == nil {
			srv.SetDoc(p)
		} else {
			srv.SetDoc(filename)
		}
		win.SetTitle(srv.DocTitle())
		win.Reload()
		win.Show()
		win.Focus()
	})

	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "mdview:", err)
		os.Exit(1)
	}
}

// launchedAsGUI reports whether the process was started from an application
// bundle rather than a terminal, in which case a file may arrive via an OS event
// instead of argv.
func launchedAsGUI() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	return strings.Contains(exe, ".app/Contents/MacOS/")
}

func usage() {
	fmt.Fprint(os.Stderr, `mdview - a minimal markdown viewer

Usage:
  mdview [flags] <file.md>

Flags:
  -t, --theme <id>    initial theme id (see --list-themes)
      --list-themes   list available themes and exit
  -v, --version       print version and exit
  -h, --help          show this help

Themes can also be swapped from the window; your choice is remembered.
`)
}
