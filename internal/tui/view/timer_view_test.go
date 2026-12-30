package view_test

import (
	"context"
	"strings"
	"testing"

	"github.com/gdamore/tcell/v2"

	"github.com/hatappi/gomodoro/internal/config"
	"github.com/hatappi/gomodoro/internal/core/event"
	"github.com/hatappi/gomodoro/internal/tui/screen"
	"github.com/hatappi/gomodoro/internal/tui/view"
)

type countingScreen struct {
	tcell.SimulationScreen
	shows int
}

func (s *countingScreen) Show() {
	s.shows++
	s.SimulationScreen.Show()
}

func TestDrawTimer(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		width, height int
	}{
		"minimum height":  {width: 70, height: 8},
		"landscape":       {width: 70, height: 20},
		"portrait":        {width: 48, height: 60},
		"large landscape": {width: 200, height: 50},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := &countingScreen{SimulationScreen: tcell.NewSimulationScreen("UTF-8")}
			if err := s.Init(); err != nil {
				t.Fatal(err)
			}
			defer s.Fini()
			s.SetSize(tt.width, tt.height)

			cfg := config.DefaultConfig()
			v := view.NewTimerView(cfg, screen.NewClient(s))
			if err := v.DrawTimer(context.Background(), 1499, "task", event.PomodoroPhaseWork, false); err != nil {
				t.Fatal(err)
			}

			// Showing intermediate states makes the timer flicker.
			if s.shows != 1 {
				t.Errorf("screen was shown %d times, want 1", s.shows)
			}

			cells, width, height := s.GetContents()
			var statusBar strings.Builder
			for _, c := range cells[width*(height-1):] {
				statusBar.WriteString(string(c.Runes))
				if _, bg, _ := c.Style.Decompose(); bg != cfg.Color.StatusBarBackground {
					t.Fatal("the last row must be filled with the status bar")
				}
			}
			if want := "(e): end timer / (Enter): stop start timer"; strings.TrimSpace(statusBar.String()) != want {
				t.Errorf("got status bar %q, want %q", statusBar.String(), want)
			}
		})
	}
}
