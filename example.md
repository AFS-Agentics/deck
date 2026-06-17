# Welcome to Deck

A Markdown-to-Terminal slide deck generator.

---

## Navigation

You can navigate the slides with:

- **Right Arrow / Space / Enter** → Next slide or reveal next bullet
- **Left Arrow / Backspace** → Previous slide
- **l** → List all slides
- **r** → Reset bullet reveal
- **q / Esc** → Quit

---

## Features

- `---` slide separators
- **Bold** and *italic* text
- Inline code styling
- Speaker notes via `<!-- -->` comments
- Incremental bullet reveals
- Syntax-highlighted code blocks

---

## Incremental Reveal

Bullets are revealed one at a time:

- First bullet point
- Second bullet point
- Third bullet point
- Fourth and final bullet point

<!-- Press Space or Enter to reveal each bullet -->

---

## Code Example

```go
func main() {
	fmt.Println("Hello, Deck!")
}
```

```python
def hello():
    print("Hello, Deck!")
```

---

## Tables

| Feature     | Status |
|-------------|--------|
| Navigation  | ✅     |
| Code Blocks | ✅     |
| Speaker Notes | ✅  |
| Export Mode | ✅     |

---

## Thank You!

Created with **deck** — a Go CLI tool for beautiful terminal presentations.

---

## Try It Yourself

1. Install deck
2. Write your markdown
3. Run `deck talk.md`
4. Present!

The end.
