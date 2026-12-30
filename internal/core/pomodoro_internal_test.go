package core

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hatappi/gomodoro/internal/config"
	"github.com/hatappi/gomodoro/internal/core/event"
	"github.com/hatappi/gomodoro/internal/domain"
	"github.com/hatappi/gomodoro/internal/storage"
	"github.com/hatappi/gomodoro/internal/storage/file"
)

const waitTimeout = 5 * time.Second

func newTestService(t *testing.T, tickInterval time.Duration) (*PomodoroService, <-chan any) {
	t.Helper()

	bus := event.NewInMemoryBus()
	ch, unsubscribe := bus.SubscribeChannel(event.AllEventTypes)
	t.Cleanup(unsubscribe)

	storage := file.NewFileStorage(config.StorageConfig{Dir: t.TempDir()})
	s := NewPomodoroService(storage, bus, config.DefaultBreakFrequency)
	s.tickInterval = tickInterval

	t.Cleanup(func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.stopTimer()
	})

	return s, ch
}

func startPomodoro(t *testing.T, s *PomodoroService, work time.Duration) *domain.Pomodoro {
	t.Helper()

	p, err := s.Start(context.Background(), work, time.Minute, time.Minute, "task")
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	return p
}

func waitForEvent(t *testing.T, ch <-chan any, want event.EventType) event.PomodoroEvent {
	t.Helper()

	timeout := time.After(waitTimeout)

	for {
		select {
		case e := <-ch:
			if ev, ok := e.(event.PomodoroEvent); ok && ev.Type == want {
				return ev
			}
		case <-timeout:
			t.Fatalf("timed out waiting for %s", want)
		}
	}
}

func TestPomodoroService_ElapsedTimeIncludesTimeBeforePause(t *testing.T) {
	t.Parallel()

	s, ch := newTestService(t, 5*time.Millisecond)
	p := startPomodoro(t, s, 20*time.Second)

	waitForEvent(t, ch, event.PomodoroTick)

	if _, err := s.Pause(context.Background(), p.ID); err != nil {
		t.Fatalf("Pause: %v", err)
	}

	if _, err := s.Resume(context.Background(), p.ID); err != nil {
		t.Fatalf("Resume: %v", err)
	}

	if got := waitForEvent(t, ch, event.PomodoroCompleted).ElapsedTime; got != 20*time.Second {
		t.Errorf("elapsed time = %s, want 20s", got)
	}
}

// blockingStorage holds the first timer update until release is closed.
type blockingStorage struct {
	storage.PomodoroStorage

	blocked atomic.Bool
	entered chan struct{}
	release chan struct{}
}

func (b *blockingStorage) UpdatePomodoroState(
	id string, state domain.PomodoroState, remainSec, elapsedSec int,
) (*domain.Pomodoro, error) {
	if b.blocked.CompareAndSwap(false, true) {
		close(b.entered)
		<-b.release
	}

	return b.PomodoroStorage.UpdatePomodoroState(id, state, remainSec, elapsedSec)
}

func TestPomodoroService_StateChangeDuringTick(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		change func(s *PomodoroService, id string) error
		// want is nil when the pomodoro is deleted.
		want *domain.PomodoroState
	}{
		"pause": {
			change: func(s *PomodoroService, id string) error {
				_, err := s.Pause(context.Background(), id)
				return err
			},
			want: new(domain.PomodoroStatePaused),
		},
		"stop": {
			change: func(s *PomodoroService, id string) error { return s.Stop(context.Background(), id) },
			want:   new(domain.PomodoroStateFinished),
		},
		"reset": {
			change: func(s *PomodoroService, _ string) error {
				_, err := s.Reset(context.Background())
				return err
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s, _ := newTestService(t, 5*time.Millisecond)
			blocking := &blockingStorage{
				PomodoroStorage: s.storage,
				entered:         make(chan struct{}),
				release:         make(chan struct{}),
			}
			s.storage = blocking

			p := startPomodoro(t, s, time.Minute)
			<-blocking.entered

			errCh := make(chan error, 1)
			go func() { errCh <- tt.change(s, p.ID) }()

			// Give the state change time to run into the update in progress.
			time.Sleep(20 * time.Millisecond)
			close(blocking.release)

			if err := <-errCh; err != nil {
				t.Fatalf("state change: %v", err)
			}

			// Long enough for several more ticks if the timer were still running.
			time.Sleep(50 * time.Millisecond)

			latest, err := s.LatestPomodoro()
			if err != nil {
				t.Fatalf("LatestPomodoro: %v", err)
			}

			switch {
			case tt.want == nil && latest != nil:
				t.Errorf("pomodoro still exists: %+v", latest)
			case tt.want != nil && latest == nil:
				t.Errorf("pomodoro is missing, want state %s", *tt.want)
			case tt.want != nil && latest.State != *tt.want:
				t.Errorf("state = %s, want %s", latest.State, *tt.want)
			}
		})
	}
}

func TestPomodoroService_LongBreakFrequency(t *testing.T) {
	t.Parallel()

	const (
		work  = domain.PomodoroPhaseWork
		short = domain.PomodoroPhaseShortBreak
		long  = domain.PomodoroPhaseLongBreak
	)

	tests := map[int][]domain.PomodoroPhase{
		2: {work, short, work, long, work, short, work, long},
		3: {work, short, work, short, work, long, work, short},
	}

	for frequency, want := range tests {
		t.Run(fmt.Sprintf("every %d work phases", frequency), func(t *testing.T) {
			t.Parallel()

			s, _ := newTestService(t, time.Hour)
			s.breakFrequency = frequency

			for i, phase := range want {
				p := startPomodoro(t, s, time.Minute)
				if p.Phase != phase {
					t.Errorf("phase %d = %s, want %s", i+1, p.Phase, phase)
				}

				if err := s.Stop(context.Background(), p.ID); err != nil {
					t.Fatalf("Stop: %v", err)
				}
			}
		})
	}
}
