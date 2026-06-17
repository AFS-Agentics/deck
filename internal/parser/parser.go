// Package parser handles reading markdown files and splitting them into slides.
// It supports:
//   - Slide separation via --- (three dashes on their own line)
//   - Title extraction from the first # heading in each slide
//   - Speaker notes extraction from HTML comments (<!-- ... -->)
//   - Bullet point extraction for incremental reveal
package parser

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/AFS-Agentics/deck/internal/slides"
)

// ParseFile reads a markdown file from the given path and parses it into a SlideDeck.
func ParseFile(path string) (*slides.SlideDeck, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading file %q: %w", path, err)
	}
	return Parse(string(data))
}

// Parse parses markdown content into a SlideDeck by splitting on --- separators.
// Returns an error if no slides are found.
func Parse(content string) (*slides.SlideDeck, error) {
	sections := splitSlides(content)
	if len(sections) == 0 {
		return nil, fmt.Errorf("no slides found in markdown content")
	}

	result := make([]slides.Slide, len(sections))
	for i, section := range sections {
		slide, err := parseSlide(section, i)
		if err != nil {
			return nil, fmt.Errorf("parsing slide %d: %w", i+1, err)
		}
		result[i] = slide
	}

	return slides.NewSlideDeck(result), nil
}

// splitSlides splits markdown content into individual slide sections
// using a line with only --- (and optional whitespace) as the separator.
// It DOES NOT split on --- inside code blocks or inline code.
func splitSlides(content string) []string {
	// Normalize line endings
	content = strings.ReplaceAll(content, "\r\n", "\n")

	lines := strings.Split(content, "\n")
	var sections []string
	var current []string
	inCodeBlock := false

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		// Track code blocks to avoid splitting inside them
		if strings.HasPrefix(trimmed, "```") {
			inCodeBlock = !inCodeBlock
			current = append(current, line)
			continue
		}

		// Only split on --- that is the entire line (trimmed) and not in a code block
		if !inCodeBlock && trimmed == "---" {
			// Start a new section
			sections = append(sections, strings.Join(current, "\n"))
			current = nil
			continue
		}

		current = append(current, line)
	}

	// Add the last section
	last := strings.Join(current, "\n")
	sections = append(sections, last)

	// Clean up: trim whitespace and remove empty sections
	var result []string
	for _, s := range sections {
		s = strings.TrimSpace(s)
		if s != "" {
			result = append(result, s)
		}
	}

	return result
}

// parseSlide extracts structured information from a single slide's markdown section.
// It identifies the title (first # heading), speaker notes (<!-- --> comments),
// and bullet points, then stores the full content for rendering.
func parseSlide(section string, index int) (slides.Slide, error) {
	lines := strings.Split(section, "\n")

	var title string
	var notesParts []string
	var contentLines []string
	var bullets []string

	// Regex to match HTML comments for speaker notes
	notesRe := regexp.MustCompile(`<!--\s*(.*?)\s*-->`)

	for _, line := range lines {
		processed := line

		// Extract speaker notes from HTML comments
		if matches := notesRe.FindStringSubmatch(line); len(matches) > 1 {
			note := strings.TrimSpace(matches[1])
			if note != "" {
				notesParts = append(notesParts, note)
			}
			// Remove the comment from the content line
			processed = notesRe.ReplaceAllString(line, "")
		}

		trimmed := strings.TrimSpace(processed)

		// Check for title (first # heading found)
		if title == "" && strings.HasPrefix(trimmed, "# ") {
			title = strings.TrimPrefix(trimmed, "# ")
		} else if title == "" && strings.HasPrefix(trimmed, "## ") {
			title = strings.TrimPrefix(trimmed, "## ")
		} else if title == "" && strings.HasPrefix(trimmed, "### ") {
			title = strings.TrimPrefix(trimmed, "### ")
		}

		// Check for bullet points
		if strings.HasPrefix(trimmed, "- ") {
			bullet := strings.TrimPrefix(trimmed, "- ")
			bullets = append(bullets, bullet)
		} else if strings.HasPrefix(trimmed, "* ") {
			bullet := strings.TrimPrefix(trimmed, "* ")
			bullets = append(bullets, bullet)
		}

		// Keep all lines for full content
		contentLines = append(contentLines, line)
	}

	// If no title found, use a default based on slide number
	if title == "" {
		title = fmt.Sprintf("Slide %d", index+1)
	}

	notes := strings.Join(notesParts, "\n")

	return slides.Slide{
		Title:   title,
		Content: strings.Join(contentLines, "\n"),
		Notes:   notes,
		Bullets: bullets,
		Number:  index + 1,
	}, nil
}
