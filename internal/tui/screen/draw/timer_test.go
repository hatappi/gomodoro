package draw_test

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"

	"github.com/hatappi/gomodoro/internal/tui/screen/draw"
)

func TestTimer(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		mag, minutes, seconds int
		want                  []string
	}{
		"base size": {
			mag: 1, minutes: 24, seconds: 59,
			want: []string{
				"#### # #    #### ####",
				"   # # #  # #    #  #",
				"#### ####   #### ####",
				"#      #  #    #    #",
				"####   #    #### ####",
			},
		},
		"magnified": {
			mag: 2, minutes: 11, seconds: 11,
			want: []string{
				"      ##        ##            ##        ##",
				"      ##        ##            ##        ##",
				"      ##        ##  ##        ##        ##",
				"      ##        ##  ##        ##        ##",
				"      ##        ##            ##        ##",
				"      ##        ##            ##        ##",
				"      ##        ##  ##        ##        ##",
				"      ##        ##  ##        ##        ##",
				"      ##        ##            ##        ##",
				"      ##        ##            ##        ##",
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := tcell.NewSimulationScreen("UTF-8")
			if err := s.Init(); err != nil {
				t.Fatal(err)
			}
			defer s.Fini()
			s.SetSize(draw.TimerBaseWidth*tt.mag, draw.TimerBaseHeight*tt.mag)

			draw.Timer(s, 0, 0, tt.mag, tt.minutes, tt.seconds, draw.WithBackgroundColor(tcell.ColorGreen))
			s.Show()

			if got, want := filledCells(s), strings.Join(tt.want, "\n"); got != want {
				t.Errorf("unexpected timer\ngot:\n%s\nwant:\n%s", got, want)
			}
		})
	}
}

// filledCells returns the screen contents where '#' marks a cell with the timer color.
func filledCells(s tcell.SimulationScreen) string {
	cells, width, _ := s.GetContents()

	var b strings.Builder
	for i, c := range cells {
		if i > 0 && i%width == 0 {
			b.WriteByte('\n')
		}
		if _, bg, _ := c.Style.Decompose(); bg == tcell.ColorGreen {
			b.WriteByte('#')
		} else {
			b.WriteByte(' ')
		}
	}

	return b.String()
}
