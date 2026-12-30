// Package draw is managed screen
package draw

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
)

const (
	// TimerBaseWidth is base width of timer.
	TimerBaseWidth = 21
	// TimerBaseHeight is base height of timer.
	TimerBaseHeight = 5
)

var glyphs = map[rune][TimerBaseHeight]string{
	'0': {"####", "#  #", "#  #", "#  #", "####"},
	'1': {"   #", "   #", "   #", "   #", "   #"},
	'2': {"####", "   #", "####", "#   ", "####"},
	'3': {"####", "   #", "####", "   #", "####"},
	'4': {"# # ", "# # ", "####", "  # ", "  # "},
	'5': {"####", "#   ", "####", "   #", "####"},
	'6': {"#   ", "#   ", "####", "#  #", "####"},
	'7': {"####", "   #", "   #", "   #", "   #"},
	'8': {"####", "#  #", "####", "#  #", "####"},
	'9': {"####", "#  #", "####", "   #", "####"},
	':': {" ", "#", " ", "#", " "},
}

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

// bigText returns the lines of text rendered with glyphs, where '#' marks a filled cell.
func bigText(text string, mag int) []string {
	lines := make([]string, 0, TimerBaseHeight*mag)

	for row := range TimerBaseHeight {
		cols := make([]string, 0, len(text))
		for _, r := range text {
			cols = append(cols, glyphs[r][row])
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
