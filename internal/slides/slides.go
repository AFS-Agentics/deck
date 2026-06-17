// Package slides defines the core data structures for the deck presentation system.
// A slide deck is a collection of slides, each containing title, content,
// speaker notes, and bullet points for incremental reveal.
package slides

import "fmt"

// Slide represents a single slide in the presentation.
type Slide struct {
	// Title is the first heading (## or ###) found in the slide markdown.
	Title string

	// Content is the full raw markdown content of the slide.
	Content string

	// Notes contains speaker notes extracted from HTML comments (<!-- -->).
	Notes string

	// Bullets is a list of bullet points extracted from lines starting with "- " or "* ".
	// Used for incremental reveal during presentation.
	Bullets []string

	// Number is the 1-based index of the slide in the deck.
	Number int
}

// SlideDeck holds all slides and tracks the current position.
type SlideDeck struct {
	Slides  []Slide
	Current int // 0-based index of the currently displayed slide
	Total   int // total number of slides
}

// NewSlideDeck creates a new SlideDeck from a slice of Slides.
func NewSlideDeck(slides []Slide) *SlideDeck {
	return &SlideDeck{
		Slides:  slides,
		Current: 0,
		Total:   len(slides),
	}
}

// Next advances to the next slide. Returns false if already at the last slide.
func (d *SlideDeck) Next() bool {
	if d.Current < d.Total-1 {
		d.Current++
		return true
	}
	return false
}

// Prev goes back to the previous slide. Returns false if already at the first slide.
func (d *SlideDeck) Prev() bool {
	if d.Current > 0 {
		d.Current--
		return true
	}
	return false
}

// CurrentSlide returns the currently displayed slide.
// Returns an empty Slide if the deck is empty or the index is invalid.
func (d *SlideDeck) CurrentSlide() Slide {
	if d.Total == 0 || d.Current < 0 || d.Current >= d.Total {
		return Slide{}
	}
	return d.Slides[d.Current]
}

// Progress returns a formatted progress string like "3/10".
func (d *SlideDeck) Progress() string {
	if d.Total == 0 {
		return "0/0"
	}
	return fmt.Sprintf("%d/%d", d.Current+1, d.Total)
}

// HasSlides returns true if the deck contains at least one slide.
func (d *SlideDeck) HasSlides() bool {
	return d.Total > 0
}

// ResetBullets returns the current slide's bullets with their reveal state.
// Used by the renderer to determine which bullets to show.
func (d *SlideDeck) CurrentBulletCount() int {
	return len(d.CurrentSlide().Bullets)
}
