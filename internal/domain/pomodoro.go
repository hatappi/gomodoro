// Package domain defines the types shared by the core, storage, API, and UI layers
package domain

import "time"

// PomodoroState represents the state of a pomodoro session.
type PomodoroState string

const (
	// PomodoroStateActive indicates a running pomodoro.
	PomodoroStateActive PomodoroState = "active"
	// PomodoroStatePaused indicates a paused pomodoro.
	PomodoroStatePaused PomodoroState = "paused"
	// PomodoroStateFinished indicates a completed pomodoro.
	PomodoroStateFinished PomodoroState = "finished"
)

// PomodoroPhase represents the phase of a pomodoro session.
type PomodoroPhase string

const (
	// PomodoroPhaseWork represents the work/focus phase of a pomodoro session.
	PomodoroPhaseWork PomodoroPhase = "work"
	// PomodoroPhaseShortBreak represents the short break phase between pomodoro sessions.
	PomodoroPhaseShortBreak PomodoroPhase = "short_break"
	// PomodoroPhaseLongBreak represents the long break phase after completing multiple pomodoro sessions.
	PomodoroPhaseLongBreak PomodoroPhase = "long_break"
)

// Pomodoro represents a pomodoro session with its current state.
// The JSON tags define the format of the storage file.
type Pomodoro struct {
	ID                string        `json:"id"`
	State             PomodoroState `json:"state"`
	StartTime         time.Time     `json:"start_time"`
	WorkDuration      time.Duration `json:"work_duration"`
	BreakDuration     time.Duration `json:"break_duration"`
	LongBreakDuration time.Duration `json:"long_break_duration"`
	RemainingTime     time.Duration `json:"remaining_time"`
	ElapsedTime       time.Duration `json:"elapsed_time"`
	Phase             PomodoroPhase `json:"phase"`
	PhaseDuration     time.Duration `json:"phase_duration"`
	PhaseCount        int           `json:"phase_count"`
	TaskID            string        `json:"task_id,omitempty"`
}
