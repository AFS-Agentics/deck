package renderer

import (
	"regexp"
	"strings"
	"testing"

	"github.com/AFS-Agentics/deck/internal/slides"
)

func TestNewRenderer(t *testing.T) {
	r := New(80, 24)
	if r == nil {
		t.Fatal("expected non-nil renderer")
	}
}

func TestRendererWidthDefaults(t *testing.T) {
	r := New(0, 0)
	if r.width != 80 {
		t.Fatalf("expected width 80, got %d", r.width)
	}
	if r.height != 24 {
		t.Fatalf("expected height 24, got %d", r.height)
	}
}

func TestRenderSlide(t *testing.T) {
	r := New(80, 24)
	slide := slides.Slide{
		Title:   "Test Slide",
		Content: "Hello, world!",
		Number:  1,
	}
	output := r.Render(slide, 0)
	if !strings.Contains(output, "Test Slide") {
		t.Fatal("output should contain slide title")
	}
	if !strings.Contains(output, "Hello, world!") {
		t.Fatal("output should contain slide content")
	}
}

func TestRenderSlideList(t *testing.T) {
	r := New(80, 24)
	deck := slides.NewSlideDeck([]slides.Slide{
		{Title: "First", Content: "Content A", Number: 1},
		{Title: "Second", Content: "Content B", Number: 2},
	})
	output := r.RenderSlideList(deck)
	if !strings.Contains(output, "First") {
		t.Fatal("list should contain 'First'")
	}
	if !strings.Contains(output, "Second") {
		t.Fatal("list should contain 'Second'")
	}
}

func TestRenderExportStripsNotes(t *testing.T) {
	r := New(80, 24)
	deck := slides.NewSlideDeck([]slides.Slide{
		{Title: "S1", Content: "Hello\n<!-- secret note -->\nWorld", Number: 1},
	})
	output := r.RenderExport(deck)
	if strings.Contains(output, "secret note") {
		t.Fatal("export should strip speaker notes")
	}
	if !strings.Contains(output, "Hello") || !strings.Contains(output, "World") {
		t.Fatal("export should keep content")
	}
}

func TestRenderProgress(t *testing.T) {
	r := New(80, 24)
	output := r.RenderProgress(1, 10)
	if !strings.Contains(output, "1/10") {
		t.Fatal("progress should show 1/10")
	}
	if !strings.Contains(output, "10%") {
		t.Fatal("progress should show 10%")
	}
}

func TestRenderProgressEdgeCases(t *testing.T) {
	r := New(80, 24)
	if r.RenderProgress(0, 0) != "" {
		t.Fatal("0/0 should return empty string")
	}
}

func TestFilterBullets(t *testing.T) {
	r := New(80, 24)
	content := "- First\n- Second\n- Third\nPlain text"
	filtered := r.filterBullets(content, 2)
	// Should show first 2 bullets, hide 3rd
	lines := strings.Split(filtered, "\n")
	if lines[2] != "" {
		t.Fatal("third bullet should be empty")
	}
}

func TestRenderTitleBar(t *testing.T) {
	r := New(80, 24)
	bar := r.renderTitleBar("My Title")
	if !strings.Contains(bar, "My Title") {
		t.Fatal("title bar should contain title")
	}
}

func TestRenderMarkdownHeadings(t *testing.T) {
	r := New(80, 24)
	input := "# H1\n## H2\n### H3\nNormal text"
	output := r.renderMarkdown(input)
	if !strings.Contains(output, "H1") || !strings.Contains(output, "H2") || !strings.Contains(output, "H3") {
		t.Fatal("output should contain all heading text")
	}
	if !strings.Contains(output, "Normal") {
		t.Fatal("output should contain normal text")
	}
}

func TestRenderMarkdownCodeBlock(t *testing.T) {
	r := New(80, 24)
	input := "```\nfmt.Println(\"hello\")\n```"
	output := r.renderMarkdown(input)
	if !strings.Contains(output, "Println") {
		t.Fatal("output should contain code content")
	}
}

func TestRenderMarkdownList(t *testing.T) {
	r := New(80, 24)
	input := "- Item one\n- Item two"
	output := r.renderMarkdown(input)
	if !strings.Contains(output, "Item one") || !strings.Contains(output, "Item two") {
		t.Fatal("output should contain list items")
	}
}

func TestRenderSpeakerNotes(t *testing.T) {
	r := New(80, 24)
	output := r.renderNotes("This is a note")
	if !strings.Contains(output, "Speaker Notes") {
		t.Fatal("notes should have header")
	}
	if !strings.Contains(output, "This is a note") {
		t.Fatal("notes should contain the note text")
	}
}

func TestFormatInline(t *testing.T) {
	tests := []struct {
		input    string
		contains []string // strings that must appear in the output (after ANSI stripped)
		excludes []string // strings that must NOT appear (raw markdown chars)
	}{
		{
			input:    "Hello `code` here",
			contains: []string{"Hello", "code", "here"},
			excludes: []string{"`"},
		},
		{
			input:    "Normal text",
			contains: []string{"Normal text"},
		},
		{
			input:    "Link [text](url)",
			contains: []string{"text", "url"},
			excludes: []string{"[", "]"}, // [] stripped, () kept as URL delimiters
		},
		{
			input:    "**bold text**",
			contains: []string{"bold text"},
			excludes: []string{"**", "*bold*"},
		},
		{
			input:    "*italic*",
			contains: []string{"italic"},
			excludes: []string{"*italic*"},
		},
		{
			input:    "**bold** and *italic*",
			contains: []string{"bold", "italic"},
			excludes: []string{"**bold**", "*italic*"},
		},
	}
	// Helper to strip ANSI codes
	stripANSI := func(s string) string {
		re := regexp.MustCompile(`\033\[[0-9;]*m`)
		return re.ReplaceAllString(s, "")
	}

	for _, tc := range tests {
		result := formatInline(tc.input)
		clean := stripANSI(result)

		for _, want := range tc.contains {
			if !strings.Contains(clean, want) {
				t.Errorf("formatInline(%q) output %q should contain %q", tc.input, clean, want)
			}
		}
		for _, exclude := range tc.excludes {
			if strings.Contains(clean, exclude) {
				t.Errorf("formatInline(%q) output %q should NOT contain raw %q", tc.input, clean, exclude)
			}
		}
	}
}
