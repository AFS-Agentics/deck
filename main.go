// Command deck is a Markdown-to-Terminal Slide Deck Generator.
//
// Usage:
//
//	deck talk.md              Start interactive presentation
//	deck talk.md --list       List all slides with titles
//	deck talk.md --export     Export cleaned markdown
//	deck --version            Show version
//	deck --help               Show help
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/AFS-Agentics/deck/internal/parser"
	"github.com/AFS-Agentics/deck/internal/renderer"
	"github.com/AFS-Agentics/deck/internal/tui"
)

const version = "0.1.0"

func printHelp() {
	fmt.Fprintf(os.Stderr, `deck v%s — Markdown-to-Terminal Slide Deck Generator

USAGE:
  deck <file.md>              Start interactive presentation
  deck <file.md> --list       List all slides
  deck <file.md> --export     Export cleaned markdown
  deck --version              Show version
  deck --help                 Show this help

CONTROLS (presentation mode):
  → ↓ Space Enter    Next slide / reveal next bullet
  ← ↑ Backspace      Previous slide
  l                  Show slide list
  r                  Reset bullet reveal on current slide
  q Esc              Quit

EXAMPLES:
  deck slides.md
  deck slides.md --list
  deck slides.md --export > clean.md
`, version)
}

func main() {
	var showVersion bool
	var showHelp bool
	var listMode bool
	var exportMode bool

	// Parse all args for flags (supports both before and after filename)
	for _, a := range os.Args[1:] {
		switch a {
		case "--version", "-v":
			showVersion = true
		case "--help", "-h":
			showHelp = true
		case "--list", "-l":
			listMode = true
		case "--export", "-e":
			exportMode = true
		}
	}

	if showVersion {
		fmt.Printf("deck v%s\n", version)
		return
	}

	if showHelp {
		printHelp()
		return
	}

	// Find the file path — first non-flag arg
	var filePath string
	for _, a := range os.Args[1:] {
		if !strings.HasPrefix(a, "-") {
			filePath = a
			break
		}
	}

	if filePath == "" {
		printHelp()
		os.Exit(1)
	}

	// Check file exists
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "error: file not found: %s\n", filePath)
		os.Exit(1)
	}

	// Parse the markdown file
	deck, err := parser.ParseFile(filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if !deck.HasSlides() {
		fmt.Fprintf(os.Stderr, "error: no slides found in %s\n", filePath)
		os.Exit(1)
	}

	r := renderer.New(80, 24)

	switch {
	case listMode:
		fmt.Print(r.RenderSlideList(deck))
	case exportMode:
		fmt.Print(r.RenderExport(deck))
	default:
		t := tui.New(deck)
		if err := t.Run(); err != nil {
			if !strings.Contains(err.Error(), "term") {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
				os.Exit(1)
			}
		}
	}
}
