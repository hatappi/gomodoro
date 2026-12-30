// Package storage provides interfaces and implementations for persisting gomodoro data
package storage

import (
	"github.com/hatappi/gomodoro/internal/domain"
)

// PomodoroStorage defines the interface for pomodoro persistence operations.
type PomodoroStorage interface {
	// SavePomodoro stores a pomodoro session
	SavePomodoro(pomodoro *domain.Pomodoro) error

	// GetLatestPomodoro retrieves the most recent pomodoro session
	GetLatestPomodoro() (*domain.Pomodoro, error)

	// GetActivePomodoro retrieves the current active pomodoro session if any
	GetActivePomodoro() (*domain.Pomodoro, error)

	// UpdatePomodoroState updates the state and remaining time of a pomodoro
	UpdatePomodoroState(id string, state domain.PomodoroState, remainSec int, elapsedSec int) (*domain.Pomodoro, error)

	// DeletePomodoro deletes a pomodoro session by ID
	DeletePomodoro(id string) error
}

// TaskStorage defines the interface for task persistence operations.
type TaskStorage interface {
	// SaveTask stores a task
	SaveTask(task *domain.Task) error

	// GetTasks retrieves all tasks
	GetTasks() ([]*domain.Task, error)

	// GetTaskByID retrieves a task by its ID
	GetTaskByID(id string) (*domain.Task, error)

	// UpdateTask updates an existing task
	UpdateTask(task *domain.Task) error

	// DeleteTask removes a task by its ID
	DeleteTask(id string) error
}

// Storage is the combined interface for all storage operations.
type Storage interface {
	PomodoroStorage
	TaskStorage
}
