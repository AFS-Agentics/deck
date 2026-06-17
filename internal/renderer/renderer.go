// Package renderer provides ANSI-terminal rendering for slides.
// It uses pure Go stdlib ANSI escape codes for all formatting.
package renderer

import (
	"fmt"
	"strings"

	"github.com/AFS-Agentics/deck/internal/slides"
)

// Terminal color and style constants.
const (
	Reset         = "\033[0m"
	Bold          = "\033[1m"
	Dim           = "\033[2m"
	Black         = "\033[30m"
	Red           = "\033[31m"
	Green         = "\033[32m"
	Yellow        = "\033[33m"
	Blue          = "\033[34m"
	Magenta       = "\033[35m"
	Cyan          = "\033[36m"
	White         = "\033[37m"
	BrightBlack   = "\033[90m"
	BrightRed     = "\033[91m"
	BrightGreen   = "\033[92m"
	BrightYellow  = "\033[93m"
	BrightBlue    = "\033[94m"
	BrightMagenta = "\033[95m"
	BrightCyan    = "\033[96m"
	BrightWhite   = "\033[97m"
	BgBlue        = "\033[44m"
	BgCyan        = "\033[46m"
	BgWhite       = "\033[47m"
	BgBlack       = "\033[40m"
	ClearScreen   = "\033[2J"
	CursorHome    = "\033[H"
	ClearLine     = "\033[2K"
)

// Renderer handles ANSI rendering of slides to the terminal.
type Renderer struct {
	width  int
	height int
}

// New creates a new Renderer with the given terminal dimensions.
func New(width, height int) *Renderer {
	if width <= 0 {
		width = 80
	}
	if height <= 0 {
		height = 24
	}
	return &Renderer{width: width, height: height}
}

// Render produces a full-screen string for the given slide.
func (r *Renderer) Render(slide slides.Slide, revealCount int) string {
	var sb strings.Builder

	sb.WriteString(ClearScreen)
	sb.WriteString(CursorHome)

	sb.WriteString(r.renderTitleBar(slide.Title))
	sb.WriteString("\n")
	sb.WriteString(r.renderContent(slide, revealCount))
	sb.WriteString("\n")

	if slide.Notes != "" {
		sb.WriteString(r.renderNotes(slide.Notes))
	}

	return sb.String()
}

// RenderSlideList produces a formatted listing of all slide titles.
func (r *Renderer) RenderSlideList(deck *slides.SlideDeck) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%s%s  ╔══════════════════════════════╗%s\n", Bold, Cyan, Reset))
	sb.WriteString(fmt.Sprintf("%s%s  ║       Slide Deck List        ║%s\n", Bold, Cyan, Reset))
	sb.WriteString(fmt.Sprintf("%s%s  ╚══════════════════════════════╝%s\n", Bold, Cyan, Reset))
	sb.WriteString("\n")

	for i, s := range deck.Slides {
		sb.WriteString(fmt.Sprintf("  %s%3d.%s %s%s%s\n",
			BrightYellow, i+1, Reset,
			Bold, s.Title, Reset))

		preview := previewContent(s.Content, 60)
		if preview != "" {
			sb.WriteString(fmt.Sprintf("       %s%s%s\n", BrightBlack, preview, Reset))
		}
		indicators := ""
		if len(s.Bullets) > 0 {
			indicators += fmt.Sprintf("%d bullets", len(s.Bullets))
		}
		if s.Notes != "" {
			if indicators != "" {
				indicators += ", "
			}
			indicators += "has notes"
		}
		if indicators != "" {
			sb.WriteString(fmt.Sprintf("       %s[%s]%s\n", BrightBlack, indicators, Reset))
		}
		sb.WriteString("\n")
	}
	return sb.String()
}

// RenderExport produces clean markdown from the deck.
func (r *Renderer) RenderExport(deck *slides.SlideDeck) string {
	var sb strings.Builder
	for i, s := range deck.Slides {
		cleaned := s.Content
		for {
			start := strings.Index(cleaned, "<!--")
			if start == -1 {
				break
			}
			end := strings.Index(cleaned[start:], "-->")
			if end == -1 {
				break
			}
			cleaned = cleaned[:start] + cleaned[start+end+3:]
		}
		cleaned = strings.TrimSpace(cleaned)
		sb.WriteString(cleaned)
		if i < len(deck.Slides)-1 {
			sb.WriteString("\n\n---\n\n")
		}
	}
	return sb.String()
}

// renderTitleBar creates a centered title bar with background color.
func (r *Renderer) renderTitleBar(title string) string {
	paddedTitle := fmt.Sprintf(" %s ", title)
	barWidth := r.width
	if barWidth < 10 {
		barWidth = 10
	}
	if len(paddedTitle) > barWidth-4 {
		paddedTitle = paddedTitle[:barWidth-7] + "... "
	}
	leftPad := (barWidth - len(paddedTitle)) / 2
	if leftPad < 1 {
		leftPad = 1
	}
	rightPad := barWidth - leftPad - len(paddedTitle)
	if rightPad < 0 {
		rightPad = 0
	}
	return fmt.Sprintf("%s%s%s%s%s",
		Bold+BgBlue+White,
		strings.Repeat(" ", leftPad),
		paddedTitle,
		strings.Repeat(" ", rightPad),
		Reset)
}

// renderContent renders the slide content with full ANSI styling.
func (r *Renderer) renderContent(slide slides.Slide, revealCount int) string {
	filtered := r.filterBullets(slide.Content, revealCount)
	return r.renderMarkdown(filtered)
}

// filterBullets removes unrevealed bullet points from content.
func (r *Renderer) filterBullets(content string, revealCount int) string {
	lines := strings.Split(content, "\n")
	var result []string
	bulletIdx := 0
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		isBullet := strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ")
		if isBullet {
			if bulletIdx < revealCount {
				result = append(result, line)
			} else {
				result = append(result, "")
			}
			bulletIdx++
		} else {
			result = append(result, line)
		}
	}
	return strings.Join(result, "\n")
}

// renderMarkdown converts markdown text to ANSI-colored terminal output.
func (r *Renderer) renderMarkdown(content string) string {
	var sb strings.Builder
	lines := strings.Split(content, "\n")
	inCodeBlock := false
	tableMode := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Code fences
		if strings.HasPrefix(trimmed, "```") {
			inCodeBlock = !inCodeBlock
			if inCodeBlock {
				sb.WriteString(fmt.Sprintf("  %s┌───────%s\n", BrightBlack, Reset))
			} else {
				sb.WriteString(fmt.Sprintf("  %s└───────%s\n", BrightBlack, Reset))
			}
			continue
		}

		if inCodeBlock {
			sb.WriteString(fmt.Sprintf("  %s│ %s%s%s\n", BrightBlack, BrightGreen, line, Reset))
			continue
		}

		// Horizontal rule
		if strings.HasPrefix(trimmed, "---") || strings.HasPrefix(trimmed, "***") || strings.HasPrefix(trimmed, "___") {
			sb.WriteString(fmt.Sprintf("  %s%s%s\n", BrightBlack, strings.Repeat("─", r.width-3), Reset))
			continue
		}

		// Tables
		if strings.Contains(trimmed, "|") && strings.Count(trimmed, "|") >= 2 {
			tableMode = true
			if strings.Contains(trimmed, "---") {
				// Header separator row
				sb.WriteString(fmt.Sprintf("  %s%s%s\n", BrightBlack, trimmed, Reset))
			} else {
				sb.WriteString(fmt.Sprintf("  %s%s%s\n", White, trimmed, Reset))
			}
			continue
		}

		// Headings
		if strings.HasPrefix(trimmed, "###### ") {
			text := strings.TrimPrefix(trimmed, "###### ")
			sb.WriteString(fmt.Sprintf("  %s%s%s\n", Dim+White, text, Reset))
			continue
		}
		if strings.HasPrefix(trimmed, "##### ") {
			text := strings.TrimPrefix(trimmed, "##### ")
			sb.WriteString(fmt.Sprintf("  %s%s%s\n", Bold+BrightBlack, text, Reset))
			continue
		}
		if strings.HasPrefix(trimmed, "#### ") {
			text := strings.TrimPrefix(trimmed, "#### ")
			sb.WriteString(fmt.Sprintf("  %s%s%s\n", Bold+White, text, Reset))
			continue
		}
		if strings.HasPrefix(trimmed, "### ") {
			text := strings.TrimPrefix(trimmed, "### ")
			sb.WriteString(fmt.Sprintf("  %s%s%s\n", Bold+Yellow, text, Reset))
			continue
		}
		if strings.HasPrefix(trimmed, "## ") {
			text := strings.TrimPrefix(trimmed, "## ")
			sb.WriteString(fmt.Sprintf("  %s%s%s\n", Bold+Green, text, Reset))
			continue
		}
		if strings.HasPrefix(trimmed, "# ") {
			text := strings.TrimPrefix(trimmed, "# ")
			sb.WriteString(fmt.Sprintf("  %s%s%s\n", Bold+Cyan, text, Reset))
			continue
		}

		// Blockquotes
		if strings.HasPrefix(trimmed, "> ") {
			text := strings.TrimPrefix(trimmed, "> ")
			sb.WriteString(fmt.Sprintf("  %s▎%s %s%s%s\n", BrightBlack, Green, text, Reset, ""))
			continue
		}

		// Unordered list items
		if strings.HasPrefix(trimmed, "- ") || strings.HasPrefix(trimmed, "* ") {
			text := strings.TrimPrefix(trimmed, "- ")
			text = strings.TrimPrefix(text, "* ")
			sb.WriteString(fmt.Sprintf("  %s •%s %s\n", BrightYellow, Reset, text))
			continue
		}

		// Ordered list items
		if len(trimmed) > 2 && trimmed[0] >= '0' && trimmed[0] <= '9' && trimmed[1] == '.' {
			sb.WriteString(fmt.Sprintf("  %s%s\n", Yellow, trimmed))
			continue
		}

		// Task list items
		if strings.HasPrefix(trimmed, "- [ ] ") {
			text := strings.TrimPrefix(trimmed, "- [ ] ")
			sb.WriteString(fmt.Sprintf("  %s⬜%s %s\n", BrightBlack, Reset, text))
			continue
		}
		if strings.HasPrefix(trimmed, "- [x] ") {
			text := strings.TrimPrefix(trimmed, "- [x] ")
			sb.WriteString(fmt.Sprintf("  %s✅%s %s\n", Green, Reset, text))
			continue
		}

		// Empty line
		if trimmed == "" {
			if tableMode {
				tableMode = false
			}
			sb.WriteString("\n")
			continue
		}

		// Inline formatting: **bold**, *italic*, `code`
		formatted := formatInline(trimmed)
		sb.WriteString(fmt.Sprintf("  %s\n", formatted))
	}

	return sb.String()
}

// formatInline processes inline markdown: **bold**, *italic*, `code`, [text](url).
func formatInline(text string) string {
	var result strings.Builder
	i := 0
	for i < len(text) {
		// Inline code: `code`
		if text[i] == '`' {
			j := i + 1
			for j < len(text) && text[j] != '`' {
				j++
			}
			if j < len(text) {
				result.WriteString(Yellow)
				result.WriteString(text[i+1 : j])
				result.WriteString(Reset)
				i = j + 1
				continue
			}
			result.WriteByte(text[i])
			i++
			continue
		}

		// Bold: **text**
		if i+2 < len(text) && text[i] == '*' && text[i+1] == '*' && text[i+2] != '*' {
			j := i + 2
			for j+1 < len(text) && !(text[j] == '*' && text[j+1] == '*') {
				j++
			}
			if j+1 < len(text) {
				result.WriteString(Bold)
				result.WriteString(text[i+2 : j])
				result.WriteString(Reset)
				i = j + 2
				continue
			}
			result.WriteByte(text[i])
			i++
			continue
		}

		// Italic: *text* (but not **)
		if i+1 < len(text) && text[i] == '*' && text[i+1] != '*' {
			j := i + 1
			for j < len(text) && text[j] != '*' {
				j++
			}
			if j < len(text) && j > i+1 {
				result.WriteString(Dim)
				result.WriteString(text[i+1 : j])
				result.WriteString(Reset)
				i = j + 1
				continue
			}
			result.WriteByte(text[i])
			i++
			continue
		}

		// Link: [text](url) — keep text, append URL in brackets
		if text[i] == '[' {
			j := i + 1
			for j < len(text) && text[j] != ']' {
				j++
			}
			if j < len(text) && j+1 < len(text) && text[j+1] == '(' {
				linkText := text[i+1 : j]
				k := j + 2
				for k < len(text) && text[k] != ')' {
					k++
				}
				if k < len(text) {
					url := text[j+2 : k]
					result.WriteString(linkText)
					if url != "" {
						result.WriteString(" (")
						result.WriteString(BrightBlack)
						result.WriteString(url)
						result.WriteString(Reset)
						result.WriteString(")")
					}
					i = k + 1
					continue
				}
			}
			result.WriteByte(text[i])
			i++
			continue
		}

		result.WriteByte(text[i])
		i++
	}
	return result.String()
}

// renderNotes displays speaker notes at the bottom.
func (r *Renderer) renderNotes(notes string) string {
	var sb strings.Builder
	sep := strings.Repeat("═", r.width)
	sb.WriteString(fmt.Sprintf("%s%s%s\n", BrightBlack, sep, Reset))
	sb.WriteString(fmt.Sprintf("%s📝 Speaker Notes%s\n", Bold+BrightYellow, Reset))
	for _, line := range strings.Split(notes, "\n") {
		sb.WriteString(fmt.Sprintf("  %s%s%s\n", BrightBlack, line, Reset))
	}
	return sb.String()
}

// RenderProgress creates a progress indicator line.
func (r *Renderer) RenderProgress(current, total int) string {
	if total <= 0 {
		return ""
	}
	barWidth := 20
	filled := int(float64(barWidth) * float64(current) / float64(total))
	if filled > barWidth {
		filled = barWidth
	}
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
	return fmt.Sprintf("\n%s  %s  %s%d/%d (%2.0f%%)%s  %s",
		BrightBlack, bar, Bold, current, total,
		float64(current)/float64(total)*100,
		Reset, BrightBlack+"Press q or Esc to quit"+Reset)
}

// previewContent extracts a plain-text preview from markdown content.
func previewContent(content string, maxLen int) string {
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") ||
			strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "<!--") {
			continue
		}
		preview := trimmed
		repl := []string{"**", "__", "*", "`"}
		for _, r := range repl {
			preview = strings.ReplaceAll(preview, r, "")
		}
		if len(preview) > maxLen {
			return preview[:maxLen] + "..."
		}
		if preview != "" {
			return preview
		}
	}
	return ""
}
