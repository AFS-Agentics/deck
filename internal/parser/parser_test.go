package parser

import (
	"testing"
)

func TestParseBasic(t *testing.T) {
	input := `# Slide 1
Hello world

---

# Slide 2
Goodbye world`

	deck, err := Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if deck.Total != 2 {
		t.Fatalf("expected 2 slides, got %d", deck.Total)
	}
	if deck.Slides[0].Title != "Slide 1" {
		t.Fatalf("expected 'Slide 1', got %q", deck.Slides[0].Title)
	}
	if deck.Slides[1].Title != "Slide 2" {
		t.Fatalf("expected 'Slide 2', got %q", deck.Slides[1].Title)
	}
}

func TestParseNoSeparator(t *testing.T) {
	input := `# Single Slide
Just one slide here.`

	deck, err := Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if deck.Total != 1 {
		t.Fatalf("expected 1 slide, got %d", deck.Total)
	}
}

func TestParseEmptyContent(t *testing.T) {
	_, err := Parse("")
	if err == nil {
		t.Fatal("expected error for empty content, got nil")
	}
}

func TestParseSpeakerNotes(t *testing.T) {
	input := `# Notes Slide
Some text
<!-- This is a speaker note -->`

	deck, err := Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if deck.Slides[0].Notes != "This is a speaker note" {
		t.Fatalf("expected 'This is a speaker note', got %q", deck.Slides[0].Notes)
	}
}

func TestParseMultipleNotes(t *testing.T) {
	input := `# Multi Notes
<!-- Note one -->
Text
<!-- Note two -->`

	deck, err := Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if deck.Slides[0].Notes != "Note one\nNote two" {
		t.Fatalf("expected 'Note one\\nNote two', got %q", deck.Slides[0].Notes)
	}
}

func TestParseBullets(t *testing.T) {
	input := `# Bullet Slide
- First bullet
- Second bullet
- Third bullet`

	deck, err := Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(deck.Slides[0].Bullets) != 3 {
		t.Fatalf("expected 3 bullets, got %d", len(deck.Slides[0].Bullets))
	}
	if deck.Slides[0].Bullets[1] != "Second bullet" {
		t.Fatalf("expected 'Second bullet', got %q", deck.Slides[0].Bullets[1])
	}
}

func TestParseMixedBullets(t *testing.T) {
	input := `# Mixed
- Dash bullet
* Star bullet`

	deck, err := Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(deck.Slides[0].Bullets) != 2 {
		t.Fatalf("expected 2 bullets, got %d", len(deck.Slides[0].Bullets))
	}
}

func TestParseSlideDeckNavigation(t *testing.T) {
	input := `# First
Content A

---

# Second
Content B

---

# Third
Content C`

	deck, err := Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if deck.CurrentSlide().Title != "First" {
		t.Fatalf("expected first slide, got %q", deck.CurrentSlide().Title)
	}

	if !deck.Next() {
		t.Fatal("expected Next() to return true")
	}
	if deck.CurrentSlide().Title != "Second" {
		t.Fatalf("expected 'Second', got %q", deck.CurrentSlide().Title)
	}

	// Go to slide 3
	if !deck.Next() {
		t.Fatal("expected Next() to return true")
	}
	if deck.CurrentSlide().Title != "Third" {
		t.Fatalf("expected 'Third', got %q", deck.CurrentSlide().Title)
	}

	// Past end — should return false
	if deck.Next() {
		t.Fatal("expected Next() past end to return false")
	}

	// Should still be last slide
	if deck.CurrentSlide().Title != "Third" {
		t.Fatalf("expected 'Third', got %q", deck.CurrentSlide().Title)
	}

	// Go back
	if !deck.Prev() {
		t.Fatal("expected Prev() to return true")
	}
	if deck.CurrentSlide().Title != "Second" {
		t.Fatalf("expected 'Second', got %q", deck.CurrentSlide().Title)
	}
}

func TestParseSlideNoTitle(t *testing.T) {
	input := `Just some text with no heading`

	deck, err := Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if deck.Slides[0].Title != "Slide 1" {
		t.Fatalf("expected default title 'Slide 1', got %q", deck.Slides[0].Title)
	}
}

func TestParseProgress(t *testing.T) {
	input := `# A

---

# B

---

# C`

	deck, err := Parse(input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if deck.Progress() != "1/3" {
		t.Fatalf("expected '1/3', got %q", deck.Progress())
	}
	deck.Next()
	if deck.Progress() != "2/3" {
		t.Fatalf("expected '2/3', got %q", deck.Progress())
	}
}
