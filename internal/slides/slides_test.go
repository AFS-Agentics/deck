package slides

import "testing"

func TestNewSlideDeck(t *testing.T) {
	slides := []Slide{
		{Title: "Slide 1", Content: "Content 1", Number: 1},
		{Title: "Slide 2", Content: "Content 2", Number: 2},
	}
	deck := NewSlideDeck(slides)
	if deck.Total != 2 {
		t.Fatalf("expected 2, got %d", deck.Total)
	}
	if deck.Current != 0 {
		t.Fatalf("expected current=0, got %d", deck.Current)
	}
}

func TestNextPrev(t *testing.T) {
	slides := []Slide{
		{Title: "S1", Number: 1},
		{Title: "S2", Number: 2},
		{Title: "S3", Number: 3},
	}
	deck := NewSlideDeck(slides)

	// Try prev on first slide
	if deck.Prev() {
		t.Fatal("Prev on first slide should return false")
	}

	// Navigate forward
	deck.Next()
	if deck.CurrentSlide().Title != "S2" {
		t.Fatalf("expected S2, got %q", deck.CurrentSlide().Title)
	}

	deck.Next()
	deck.Next() // past end
	if deck.Next() {
		t.Fatal("Next past end should return false")
	}
	if deck.CurrentSlide().Title != "S3" {
		t.Fatalf("expected S3, got %q", deck.CurrentSlide().Title)
	}

	// Navigate backward
	deck.Prev()
	if deck.CurrentSlide().Title != "S2" {
		t.Fatalf("expected S2, got %q", deck.CurrentSlide().Title)
	}
}

func TestEmptyDeck(t *testing.T) {
	deck := NewSlideDeck(nil)
	if deck.HasSlides() {
		t.Fatal("empty deck should not have slides")
	}
	if deck.Progress() != "0/0" {
		t.Fatalf("expected '0/0', got %q", deck.Progress())
	}
	slide := deck.CurrentSlide()
	if slide.Title != "" {
		t.Fatalf("expected empty slide, got %v", slide)
	}
}

func TestCurrentBulletCount(t *testing.T) {
	slides := []Slide{
		{Bullets: []string{"a", "b", "c"}, Number: 1},
	}
	deck := NewSlideDeck(slides)
	if deck.CurrentBulletCount() != 3 {
		t.Fatalf("expected 3 bullets, got %d", deck.CurrentBulletCount())
	}
}
