// Package conv provides functions for converting between GraphQL and core types.
package conv

import (
	"fmt"
	"time"

	gqlgen "github.com/hatappi/gomodoro/internal/client/graphql/generated"
	"github.com/hatappi/gomodoro/internal/domain"
)

// ToCorePomodoro converts a GraphQL PomodoroDetails to a core Pomodoro.
func ToCorePomodoro(pomodoro gqlgen.PomodoroDetails) (*domain.Pomodoro, error) {
	state, err := convertPomodoroStateToEvent(pomodoro.State)
	if err != nil {
		return nil, err
	}

	phase, err := convertPomodoroPhaseToEvent(pomodoro.Phase)
	if err != nil {
		return nil, err
	}

	return &domain.Pomodoro{
		ID:            pomodoro.Id,
		State:         state,
		StartTime:     pomodoro.StartTime,
		TaskID:        pomodoro.TaskId,
		Phase:         phase,
		PhaseCount:    pomodoro.PhaseCount,
		RemainingTime: time.Duration(pomodoro.RemainingTimeSec) * time.Second,
		ElapsedTime:   time.Duration(pomodoro.ElapsedTimeSec) * time.Second,
	}, nil
}

func convertPomodoroStateToEvent(state gqlgen.PomodoroState) (domain.PomodoroState, error) {
	switch state {
	case gqlgen.PomodoroStateActive:
		return domain.PomodoroStateActive, nil
	case gqlgen.PomodoroStatePaused:
		return domain.PomodoroStatePaused, nil
	case gqlgen.PomodoroStateFinished:
		return domain.PomodoroStateFinished, nil
	default:
		return domain.PomodoroState(""), fmt.Errorf("unknown pomodoro state: %s", state)
	}
}

func convertPomodoroPhaseToEvent(phase gqlgen.PomodoroPhase) (domain.PomodoroPhase, error) {
	switch phase {
	case gqlgen.PomodoroPhaseWork:
		return domain.PomodoroPhaseWork, nil
	case gqlgen.PomodoroPhaseShortBreak:
		return domain.PomodoroPhaseShortBreak, nil
	case gqlgen.PomodoroPhaseLongBreak:
		return domain.PomodoroPhaseLongBreak, nil
	default:
		return domain.PomodoroPhase(""), fmt.Errorf("unknown pomodoro phase: %s", phase)
	}
}
