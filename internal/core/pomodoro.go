// Package core provides the core business logic for the application
package core

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/hatappi/go-kit/log"

	"github.com/hatappi/gomodoro/internal/core/event"
	"github.com/hatappi/gomodoro/internal/domain"
	"github.com/hatappi/gomodoro/internal/storage"
)

const (
	defaultTickInterval = 1 * time.Second

	// phasesPerWork is the number of phases counted for each work phase: the work itself and its break.
	phasesPerWork = 2
)

// PomodoroService provides operations for managing pomodoro sessions.
type PomodoroService struct {
	storage  storage.PomodoroStorage
	eventBus event.EventBus

	// breakFrequency is the number of work phases before a long break.
	breakFrequency int

	// tickInterval is how often one second of the session is counted. Tests shorten it.
	tickInterval time.Duration

	// mu serializes state changes, including the ones made by the timer goroutine.
	mu sync.Mutex
	// cancelTimer stops the running timer. It is nil when no timer is running.
	cancelTimer context.CancelFunc
}

// NewPomodoroService creates a new pomodoro service instance.
// A long break follows every breakFrequency work phases.
func NewPomodoroService(
	storage storage.PomodoroStorage,
	eventBus event.EventBus,
	breakFrequency int,
) *PomodoroService {
	return &PomodoroService{
		storage:        storage,
		eventBus:       eventBus,
		breakFrequency: breakFrequency,
		tickInterval:   defaultTickInterval,
	}
}

// Start begins a new pomodoro session.
func (s *PomodoroService) Start(
	ctx context.Context,
	workDuration,
	breakDuration time.Duration,
	longBreakDuration time.Duration,
	taskID string,
) (*domain.Pomodoro, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	latestPomodoro, err := s.LatestPomodoro()
	if err != nil {
		return nil, fmt.Errorf("failed to get latest pomodoro: %w", err)
	}

	if latestPomodoro != nil && latestPomodoro.State == domain.PomodoroStateActive {
		return nil, fmt.Errorf("active pomodoro session already exists")
	}

	phase, duration, phaseCount := s.determinePhaseAndDuration(
		latestPomodoro,
		workDuration,
		breakDuration,
		longBreakDuration,
	)

	pomodoro := &domain.Pomodoro{
		ID:                uuid.New().String(),
		State:             domain.PomodoroStateActive,
		StartTime:         time.Now(),
		WorkDuration:      workDuration,
		BreakDuration:     breakDuration,
		LongBreakDuration: longBreakDuration,
		RemainingTime:     duration,
		Phase:             phase,
		PhaseDuration:     duration,
		PhaseCount:        phaseCount,
		TaskID:            taskID,
	}

	if err := s.storage.SavePomodoro(pomodoro); err != nil {
		return nil, fmt.Errorf("failed to save pomodoro: %w", err)
	}

	s.publishPomodoroEvent(event.PomodoroStarted, pomodoro)

	s.startTimer(ctx, pomodoro)

	return pomodoro, nil
}

// Pause pauses an active pomodoro session.
func (s *PomodoroService) Pause(_ context.Context, id string) (*domain.Pomodoro, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	activePomodoro, err := s.storage.GetActivePomodoro()
	if err != nil {
		return nil, fmt.Errorf("failed to get active pomodoro: %w", err)
	}

	if activePomodoro == nil {
		return nil, fmt.Errorf("no active pomodoro found")
	}

	pomodoro, err := s.storage.UpdatePomodoroState(
		id,
		domain.PomodoroStatePaused,
		int(activePomodoro.RemainingTime.Seconds()),
		int(activePomodoro.ElapsedTime.Seconds()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update pomodoro state: %w", err)
	}

	s.stopTimer()
	s.publishPomodoroEvent(event.PomodoroPaused, pomodoro)

	return pomodoro, nil
}

// Resume resumes a paused pomodoro session.
func (s *PomodoroService) Resume(ctx context.Context, id string) (*domain.Pomodoro, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	activePomodoro, err := s.storage.GetActivePomodoro()
	if err != nil {
		return nil, fmt.Errorf("failed to get active pomodoro: %w", err)
	}

	if activePomodoro == nil {
		return nil, fmt.Errorf("no active pomodoro found")
	}

	if activePomodoro.State != domain.PomodoroStatePaused {
		return nil, fmt.Errorf("pomodoro is not paused")
	}

	pomodoro, err := s.storage.UpdatePomodoroState(
		id,
		domain.PomodoroStateActive,
		int(activePomodoro.RemainingTime.Seconds()),
		int(activePomodoro.ElapsedTime.Seconds()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update pomodoro state: %w", err)
	}

	s.publishPomodoroEvent(event.PomodoroResumed, pomodoro)

	s.startTimer(ctx, pomodoro)

	return pomodoro, nil
}

// Stop stops the current pomodoro session.
func (s *PomodoroService) Stop(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	activePomodoro, err := s.storage.GetActivePomodoro()
	if err != nil {
		return fmt.Errorf("failed to get active pomodoro: %w", err)
	}

	if activePomodoro == nil {
		return fmt.Errorf("no active pomodoro found")
	}

	pomodoro, err := s.storage.UpdatePomodoroState(
		id,
		domain.PomodoroStateFinished,
		0,
		int(activePomodoro.ElapsedTime.Seconds()),
	)
	if err != nil {
		return fmt.Errorf("failed to update pomodoro state: %w", err)
	}

	s.stopTimer()
	s.publishPomodoroEvent(event.PomodoroStopped, pomodoro)

	return nil
}

// Reset resets the current pomodoro session and clears the phase count.
func (s *PomodoroService) Reset(_ context.Context) (*domain.Pomodoro, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	latestPomodoro, err := s.storage.GetLatestPomodoro()
	if err != nil {
		return nil, fmt.Errorf("failed to get latest pomodoro: %w", err)
	}

	if latestPomodoro == nil {
		return nil, fmt.Errorf("no pomodoro found")
	}

	pomodoro, err := s.storage.UpdatePomodoroState(
		latestPomodoro.ID,
		domain.PomodoroStateFinished,
		0,
		int(latestPomodoro.ElapsedTime.Seconds()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update pomodoro state: %w", err)
	}

	s.stopTimer()

	err = s.storage.DeletePomodoro(latestPomodoro.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to delete pomodoro: %w", err)
	}

	s.publishPomodoroEvent(event.PomodoroReset, pomodoro)

	return pomodoro, nil
}

// Delete deletes a pomodoro session by ID.
func (s *PomodoroService) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	err := s.storage.DeletePomodoro(id)
	if err != nil {
		return fmt.Errorf("failed to delete pomodoro: %w", err)
	}

	return nil
}

// ActivePomodoro retrieves the current active pomodoro session if any.
func (s *PomodoroService) ActivePomodoro() (*domain.Pomodoro, error) {
	pomodoro, err := s.storage.GetActivePomodoro()
	if err != nil {
		return nil, fmt.Errorf("failed to get active pomodoro: %w", err)
	}

	if pomodoro == nil {
		return nil, fmt.Errorf("no active pomodoro found")
	}

	return pomodoro, nil
}

// LatestPomodoro retrieves the most recent pomodoro session.
func (s *PomodoroService) LatestPomodoro() (*domain.Pomodoro, error) {
	pomodoro, err := s.storage.GetLatestPomodoro()
	if err != nil {
		return nil, fmt.Errorf("failed to get latest pomodoro: %w", err)
	}

	return pomodoro, nil
}

// startTimer starts the timer for a pomodoro session, replacing any running one.
// The caller must hold s.mu.
func (s *PomodoroService) startTimer(ctx context.Context, pomodoro *domain.Pomodoro) {
	s.stopTimer()

	// The timer must outlive the request that started it.
	timerCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	s.cancelTimer = cancel

	go s.runTimer(
		timerCtx,
		pomodoro.ID,
		int(pomodoro.RemainingTime.Seconds()),
		int(pomodoro.ElapsedTime.Seconds()),
	)
}

// stopTimer stops any running timer.
// The caller must hold s.mu, so the timer cannot change the pomodoro once this returns.
func (s *PomodoroService) stopTimer() {
	if s.cancelTimer != nil {
		s.cancelTimer()
		s.cancelTimer = nil
	}
}

// runTimer counts down until the pomodoro completes or ctx is canceled.
func (s *PomodoroService) runTimer(ctx context.Context, id string, remainingSecs, elapsedSecs int) {
	ticker := time.NewTicker(s.tickInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			remainingSecs--
			elapsedSecs++

			if completed := s.tick(ctx, id, remainingSecs, elapsedSecs); completed {
				return
			}
		}
	}
}

// tick records one elapsed second and reports whether the pomodoro has completed.
func (s *PomodoroService) tick(ctx context.Context, id string, remainingSecs, elapsedSecs int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	// The timer may have been stopped while this tick was waiting for the lock.
	if ctx.Err() != nil {
		return false
	}

	s.updateAndPublish(ctx, event.PomodoroTick, id, domain.PomodoroStateActive, remainingSecs, elapsedSecs)

	if remainingSecs > 0 {
		return false
	}

	s.updateAndPublish(ctx, event.PomodoroCompleted, id, domain.PomodoroStateFinished, 0, elapsedSecs)
	s.stopTimer()

	return true
}

func (s *PomodoroService) updateAndPublish(
	ctx context.Context,
	eventType event.EventType,
	id string,
	state domain.PomodoroState,
	remainingSecs, elapsedSecs int,
) {
	pomodoro, err := s.storage.UpdatePomodoroState(id, state, remainingSecs, elapsedSecs)
	if err != nil {
		log.FromContext(ctx).Error(err, "Failed to update pomodoro state", "eventType", eventType)
		return
	}

	s.publishPomodoroEvent(eventType, pomodoro)
}

// publishPomodoroEvent publishes a pomodoro event to the event bus.
func (s *PomodoroService) publishPomodoroEvent(eventType event.EventType, p *domain.Pomodoro) {
	e := event.PomodoroEvent{
		Type:          eventType,
		Timestamp:     time.Now(),
		ID:            p.ID,
		State:         p.State,
		RemainingTime: p.RemainingTime,
		ElapsedTime:   p.ElapsedTime,
		TaskID:        p.TaskID,
		Phase:         p.Phase,
		PhaseCount:    p.PhaseCount,
		PhaseDuration: p.PhaseDuration,
	}

	s.eventBus.Publish(e)
}

func (s *PomodoroService) determinePhaseAndDuration(
	latestPomodoro *domain.Pomodoro,
	workDuration, breakDuration,
	longBreakDuration time.Duration,
) (domain.PomodoroPhase, time.Duration, int) {
	if latestPomodoro == nil {
		return domain.PomodoroPhaseWork, workDuration, 1
	}

	phaseCount := latestPomodoro.PhaseCount + 1

	breakPhases := []domain.PomodoroPhase{domain.PomodoroPhaseShortBreak, domain.PomodoroPhaseLongBreak}
	if slices.Contains(breakPhases, latestPomodoro.Phase) {
		return domain.PomodoroPhaseWork, workDuration, phaseCount
	}

	if phaseCount%(phasesPerWork*s.breakFrequency) == 0 {
		return domain.PomodoroPhaseLongBreak, longBreakDuration, phaseCount
	}

	return domain.PomodoroPhaseShortBreak, breakDuration, phaseCount
}
