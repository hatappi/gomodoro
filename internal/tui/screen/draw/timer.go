// Package draw is managed screen
package draw

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
)

// Timer draws the time as big text magnified by mag. The caller is responsible for showing the screen.
func Timer(s tcell.Screen, x, y, mag, minutes, seconds int, opts ...Option) {
	style := tcell.StyleDefault
	for _, opt := range opts {
		style = opt(style)
	}

	for row, line := range bigText(fmt.Sprintf("%02d:%02d", minutes, seconds), mag) {
		for col, c := range line {
			if c == '#' {
				s.SetContent(x+col, y+row, ' ', nil, style)
			}
		}
	}
}

// bigText returns the lines of text where '#' marks a filled cell.
func bigText(text string, mag int) []string {
	lines := make([]string, 0, TimerBaseHeight*mag)

	for row := range TimerBaseHeight {
		cols := make([]string, 0, len(text))
		for _, r := range text {
			cols = append(cols, glyph(r)[row])
		}

		var line strings.Builder
		for _, c := range strings.Join(cols, " ") {
			line.WriteString(strings.Repeat(string(c), mag))
		}

		for range mag {
			lines = append(lines, line.String())
		}
	}

	return lines
}

// glyph returns the rows of a digit or the separator.
func glyph(r rune) []string {
	if r == ':' {
		return strings.Fields(separator)
	}

	return strings.Fields(numbers[r-'0'])
}
