# mdview

A **minimal** markdown viewer built with [Wails v3](https://wails.io). It opens a
markdown file, lets you _swap themes_, and that's it.

## Features

- Native window, no browser chrome
- Six built-in themes, light and dark
- Syntax highlighted code blocks
- GitHub Flavored Markdown: tables, task lists, ~~strikethrough~~, footnotes[^1]

> Themes are remembered between runs. Press `t` to cycle through them.

### A code sample

```go
package main

import "fmt"

func main() {
    // mdview renders this with theme-matched highlighting
    for i, name := range []string{"github", "dracula", "nord"} {
        fmt.Printf("%d: %s\n", i, name)
    }
}
```

### A table

| Theme            | Mode  | Chroma style      |
|------------------|-------|-------------------|
| GitHub Light     | light | `github`          |
| Dracula          | dark  | `dracula`         |
| Solarized Dark   | dark  | `solarized-dark`  |

### A task list

- [x] Open a markdown file
- [x] Swap themes
- [ ] Anything else

Inline `code`, **bold**, _italic_, and a horizontal rule:

---

[^1]: Footnotes are supported too.
