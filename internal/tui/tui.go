// Package tui handles terminal interaction for the deck slideshow.
// It manages raw terminal mode, keyboard input, and screen rendering.
package tui

import (
	"fmt"
	"os"

	"github.com/AFS-Agentics/deck/internal/renderer"
	"github.com/AFS-Agentics/deck/internal/slides"
	"golang.org/x/term"
)

// TUI manages the terminal-based slide presentation.
type TUI struct {
	deck         *slides.SlideDeck
	renderer     *renderer.Renderer
	revealCount  int
	oldState     *term.State
}

// New creates a new TUI for the given slide deck.
func New(deck *slides.SlideDeck) *TUI {
	return &TUI{
		deck:        deck,
		revealCount: 0,
	}
}

// Run starts the interactive presentation mode.
func (t *TUI) Run() error {
	width, height, err := term.GetSize(int(os.Stdin.Fd()))
	if err != nil {
		width, height = 80, 24
	}

	t.renderer = renderer.New(width, height)

	// Enter raw terminal mode
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return fmt.Errorf("failed to enter raw terminal mode: %w", err)
	}
	t.oldState = oldState
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	// Render the first slide
	t.renderCurrent()
	return t.eventLoop()
}

// eventLoop handles keyboard input in raw mode.
func (t *TUI) eventLoop() error {
	buf := make([]byte, 3)
	for {
		n, err := os.Stdin.Read(buf)
		if err != nil {
			return err
		}
		if n == 0 {
			continue
		}

		switch {
		// ESC or 'q' to quit
		case buf[0] == 27 && n == 1:
			return nil
		case buf[0] == 'q':
			return nil

		// Arrow keys send ESC [ A/B/C/D
		case buf[0] == 27 && n >= 3:
			switch buf[2] {
			case 'C', 'B': // Right arrow or Down arrow => next
				t.next()
			case 'D', 'A': // Left arrow or Up arrow => previous
				t.prev()
			}

		// Space, Enter => next / reveal
		case buf[0] == ' ' || buf[0] == '\r' || buf[0] == '\n':
			t.next()

		// Backspace => previous
		case buf[0] == 127 || buf[0] == '\b':
			t.prev()

		// 'l' or 'L' => toggle list view
		case buf[0] == 'l' || buf[0] == 'L':
			t.showList()

		// 'r' or 'R' => reset reveal
		case buf[0] == 'r' || buf[0] == 'R':
			t.resetReveal()
		}
	}
}

// next advances to the next state (reveal bullet or next slide).
func (t *TUI) next() {
	slide := t.deck.CurrentSlide()
	if t.revealCount < len(slide.Bullets) {
		t.revealCount++
		t.renderCurrent()
		return
	}
	if t.deck.Next() {
		t.revealCount = 0
		t.renderCurrent()
	}
}

// prev goes to the previous slide.
func (t *TUI) prev() {
	if t.deck.Prev() {
		t.revealCount = 0
		t.renderCurrent()
	}
}

// resetReveal resets bullet reveal on the current slide.
func (t *TUI) resetReveal() {
	t.revealCount = 0
	t.renderCurrent()
}

// showList renders the slide list overlay.
func (t *TUI) showList() {
	// Exit raw mode temporarily for list display
	term.Restore(int(os.Stdin.Fd()), t.oldState)
	defer func() {
		oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
		if err == nil {
			t.oldState = oldState
		}
	}()

	// Clear and show list
	fmt.Print(renderer.ClearScreen, renderer.CursorHome)
	fmt.Print(t.renderer.RenderSlideList(t.deck))
	fmt.Print("\n  Press any key to return to presentation...")

	// Wait for key press
	buf := make([]byte, 3)
	os.Stdin.Read(buf)
}

// renderCurrent renders the current slide to the terminal.
func (t *TUI) renderCurrent() {
	slide := t.deck.CurrentSlide()
	output := t.renderer.Render(slide, t.revealCount)
	output += t.renderer.RenderProgress(t.deck.Current+1, t.deck.Total)
	fmt.Print(output)
}
