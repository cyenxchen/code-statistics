// Package progress provides a simple progress bar for CLI output.
package progress

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
)

// Bar represents a progress bar.
type Bar struct {
	total   int
	current int
	width   int
	message string
	output  io.Writer
	mu      sync.Mutex
}

// NewBar creates a new progress bar.
func NewBar(total int, message string) *Bar {
	return &Bar{
		total:   total,
		current: 0,
		width:   30,
		message: message,
		output:  os.Stderr,
	}
}

// Update updates the progress bar to the given value.
func (b *Bar) Update(current int) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.current = current
	b.render()
}

// Increment increments the progress by 1.
func (b *Bar) Increment() {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.current++
	b.render()
}

// Done completes the progress bar and moves to the next line.
func (b *Bar) Done() {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.current = b.total
	b.render()
	fmt.Fprintln(b.output) // Move to next line
}

// Clear clears the progress bar line.
func (b *Bar) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()

	// Clear the line with spaces and return to beginning
	fmt.Fprintf(b.output, "\r%s\r", strings.Repeat(" ", 80))
}

func (b *Bar) render() {
	if b.total == 0 {
		return
	}

	percent := float64(b.current) / float64(b.total)
	filled := int(percent * float64(b.width))
	if filled > b.width {
		filled = b.width
	}

	bar := strings.Repeat("=", filled)
	if filled < b.width {
		bar += ">"
		bar += strings.Repeat(" ", b.width-filled-1)
	}

	fmt.Fprintf(b.output, "\r%s [%s] %d/%d", b.message, bar, b.current, b.total)
}

// Spinner represents a simple spinner for indeterminate progress.
type Spinner struct {
	message string
	output  io.Writer
	frames  []string
	frame   int
	mu      sync.Mutex
}

// NewSpinner creates a new spinner.
func NewSpinner(message string) *Spinner {
	return &Spinner{
		message: message,
		output:  os.Stderr,
		frames:  []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
		frame:   0,
	}
}

// Spin advances the spinner by one frame.
func (s *Spinner) Spin() {
	s.mu.Lock()
	defer s.mu.Unlock()

	fmt.Fprintf(s.output, "\r%s %s", s.frames[s.frame], s.message)
	s.frame = (s.frame + 1) % len(s.frames)
}

// Done completes the spinner.
func (s *Spinner) Done() {
	s.mu.Lock()
	defer s.mu.Unlock()

	fmt.Fprintf(s.output, "\r✓ %s\n", s.message)
}

// Clear clears the spinner line.
func (s *Spinner) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()

	fmt.Fprintf(s.output, "\r%s\r", strings.Repeat(" ", 80))
}
