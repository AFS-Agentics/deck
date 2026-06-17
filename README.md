<p align="center">
  <img src="cover.png" alt="deck — Markdown-to-Terminal Slide Deck Generator" width="100%">
</p>

# deck

**deck** is a Go CLI tool that turns Markdown files into beautiful, interactive terminal slide presentations. Perfect for lightning talks, demos, and developer-first presentations.

[![Go Version](https://img.shields.io/badge/go-1.25.6-00ADD8?logo=go)](https://golang.org)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![CLI](https://img.shields.io/badge/tool-cli-lightgrey)](https://github.com/AFS-Agentics/deck)

---

## Features

- **Markdown-driven** — Write slides in familiar Markdown with `---` as slide separators
- **Full-screen terminal rendering** — Beautiful ANSI output with colors, headings, code blocks
- **Keyboard navigation** — Arrow keys, Space/Enter, Backspace, Esc/q
- **Incremental bullet reveal** — Reveal bullet points one at a time
- **Speaker notes** — Hide notes in HTML comments (`<!-- -->`)
- **Code syntax highlighting** — Inline code and code blocks with color
- **Slide list** — Press `l` to see all slides
- **Export mode** — Clean markdown export strips speaker notes
- **No external runtime deps** — Single Go binary, zero configuration

## Installation

### Via Go install

```bash
go install github.com/AFS-Agentics/deck@latest
```

### Via source

```bash
git clone https://github.com/AFS-Agentics/deck.git
cd deck
make build
sudo make install
```

### Verify

```bash
deck --version
```

## Quick Start

1. **Create a markdown file** with `---` slide separators:

```markdown
# Introduction
Welcome to my presentation!

---

## Agenda
- Point one
- Point two
- Point three
```

2. **Run it:**

```bash
deck slides.md
```

3. Navigate with arrow keys, press `q` to quit.

## Usage

```
deck <file.md>              Start interactive presentation
deck <file.md> --list       List all slides
deck <file.md> --export     Export cleaned markdown
deck --version              Show version
deck --help                 Show help
```

### Presentation Controls

| Key | Action |
|-----|--------|
| `→` `↓` `Space` `Enter` | Next slide / reveal next bullet |
| `←` `↑` `Backspace` | Previous slide |
| `l` | Show slide list |
| `r` | Reset bullet reveal |
| `q` `Esc` | Quit |

## Markdown Format

### Slide Separator

Use `---` on its own line to separate slides:

```markdown
# Slide 1
Content for slide 1

---

# Slide 2
Content for slide 2
```

### Headings

```markdown
# H1 — Slide Title (Cyan)
## H2 — Section Title (Green)
### H3 — Subsection (Yellow)
```

### Text Formatting

```markdown
**Bold text**
*Italic text*
`Inline code`
[Link text](url)
```

### Lists

```markdown
- Bullet point
- Another bullet

1. Ordered item
2. Second item
```

### Code Blocks

````markdown
```go
func main() {
    fmt.Println("Hello!")
}
```
````

### Speaker Notes

```markdown
<!-- This text won't appear in the main slide -->
```

Speaker notes display at the bottom of the slide in dimmed text.

### Tables

```markdown
| Feature     | Status |
|-------------|--------|
| Navigation  | ✅     |
| Export      | ✅     |
```

### Task Lists

```markdown
- [x] Completed item
- [ ] Pending item
```

## Examples

### Basic Presentation

See [`example.md`](example.md) for a full 8-slide demo presentation:

```bash
deck example.md --list
deck example.md
```

### Export Clean Markdown

```bash
deck talk.md --export > clean.md
```

## Development

### Prerequisites

- Go 1.25+
- Make

### Build & Test

```bash
make build     # Build the binary
make test      # Run all tests
make install   # Install to /usr/local/bin
make clean     # Remove build artifacts
```

### Project Structure

```
deck/
├── main.go                    # CLI entry point
├── Makefile                   # Build automation
├── example.md                 # Demo presentation
├── cover.png                  # Project cover image
├── internal/
│   ├── slides/slides.go       # Data structures (Slide, SlideDeck)
│   ├── parser/parser.go       # Markdown parser
│   ├── renderer/renderer.go   # ANSI terminal renderer
│   └── tui/tui.go             # Interactive terminal UI
└── tests/                     # Integration tests (future)
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing`)
3. Commit changes (`git commit -am 'Add amazing feature'`)
4. Push (`git push origin feature/amazing`)
5. Open a Pull Request

## License

MIT License — see [LICENSE](LICENSE) for details.

---

<p align="center">
  Built by <a href="https://github.com/AFS-Agentics">AFS Agentics</a>
</p>
