// Package file provides a file-based implementation of the storage interfaces
package file

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gofrs/flock"

	"github.com/hatappi/gomodoro/internal/config"
	"github.com/hatappi/gomodoro/internal/storage"
)

const (
	// Default permissions for files.
	filePermissions = 0o600

	// lockFileName differs from the "gomodoro.lock" used by older versions,
	// which refuse to start while a file with that name exists.
	lockFileName = "storage.lock"

	// lockTimeout is how long to wait for another process to release the lock.
	lockTimeout = 3 * time.Second
	// lockRetryInterval is how often to retry while waiting for the lock.
	lockRetryInterval = 10 * time.Millisecond
)

// FileStorage implements storage.Storage using local JSON files.
//
//nolint:revive
type FileStorage struct {
	pomodoroFile string
	tasksFile    string
	// fileLock is held by the OS and released when the process exits, even if it crashes.
	fileLock *flock.Flock
	mu       sync.Mutex
}

// NewFileStorage creates a new file storage instance.
func NewFileStorage(storageCfg config.StorageConfig) *FileStorage {
	baseDir := storageCfg.Dir

	pomodoroFile := filepath.Join(baseDir, "pomodoro.json")
	tasksFile := filepath.Join(baseDir, "tasks.json")

	return &FileStorage{
		pomodoroFile: pomodoroFile,
		tasksFile:    tasksFile,
		fileLock:     flock.New(filepath.Join(baseDir, lockFileName), flock.SetPermissions(filePermissions)),
	}
}

func (f *FileStorage) lock() error {
	ctx, cancel := context.WithTimeout(context.Background(), lockTimeout)
	defer cancel()

	if _, err := f.fileLock.TryLockContext(ctx, lockRetryInterval); err != nil {
		return fmt.Errorf("failed to acquire storage lock: %w", err)
	}

	return nil
}

func (f *FileStorage) withFileLock(fn func() error) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if err := f.lock(); err != nil {
		return err
	}
	defer func() {
		_ = f.fileLock.Unlock()
	}()

	return fn()
}

// SavePomodoro persists a pomodoro to the file.
func (f *FileStorage) SavePomodoro(pomodoro *storage.Pomodoro) error {
	return f.withFileLock(func() error {
		data, err := json.MarshalIndent(pomodoro, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal pomodoro: %w", err)
		}

		if err := os.WriteFile(f.pomodoroFile, data, filePermissions); err != nil {
			return fmt.Errorf("failed to write pomodoro file: %w", err)
		}

		return nil
	})
}

// GetLatestPomodoro retrieves the latest pomodoro.
func (f *FileStorage) GetLatestPomodoro() (*storage.Pomodoro, error) {
	var pomodoro *storage.Pomodoro

	err := f.withFileLock(func() error {
		if _, err := os.Stat(f.pomodoroFile); os.IsNotExist(err) {
			return nil
		}

		data, err := os.ReadFile(f.pomodoroFile)
		if err != nil {
			return fmt.Errorf("failed to read pomodoro file: %w", err)
		}

		if len(data) == 0 {
			return nil
		}

		var p storage.Pomodoro
		if err := json.Unmarshal(data, &p); err != nil {
			return fmt.Errorf("failed to unmarshal pomodoro: %w", err)
		}

		pomodoro = &p

		return nil
	})

	return pomodoro, err
}

// GetActivePomodoro retrieves the current active pomodoro.
func (f *FileStorage) GetActivePomodoro() (*storage.Pomodoro, error) {
	var pomodoro *storage.Pomodoro

	err := f.withFileLock(func() error {
		if _, err := os.Stat(f.pomodoroFile); os.IsNotExist(err) {
			return nil
		}

		data, err := os.ReadFile(f.pomodoroFile)
		if err != nil {
			return fmt.Errorf("failed to read pomodoro file: %w", err)
		}

		if len(data) == 0 {
			return nil
		}

		var p storage.Pomodoro
		if err := json.Unmarshal(data, &p); err != nil {
			return fmt.Errorf("failed to unmarshal pomodoro: %w", err)
		}

		if p.State == storage.PomodoroStateActive || p.State == storage.PomodoroStatePaused {
			pomodoro = &p
		}

		return nil
	})

	return pomodoro, err
}

// UpdatePomodoroState updates the state and remaining time of a pomodoro.
func (f *FileStorage) UpdatePomodoroState(
	id string,
	state storage.PomodoroState,
	remainSec int,
	elapsedSec int,
) (*storage.Pomodoro, error) {
	var pomodoro *storage.Pomodoro

	err := f.withFileLock(func() error {
		if _, err := os.Stat(f.pomodoroFile); os.IsNotExist(err) {
			return fmt.Errorf("no active pomodoro found")
		}

		data, err := os.ReadFile(f.pomodoroFile)
		if err != nil {
			return fmt.Errorf("failed to read pomodoro file: %w", err)
		}

		if unmarshalErr := json.Unmarshal(data, &pomodoro); unmarshalErr != nil {
			return fmt.Errorf("failed to unmarshal pomodoro: %w", unmarshalErr)
		}

		if pomodoro.ID != id {
			return fmt.Errorf("pomodoro ID mismatch")
		}

		pomodoro.State = state
		pomodoro.RemainingTime = time.Duration(remainSec) * time.Second
		pomodoro.ElapsedTime = time.Duration(elapsedSec) * time.Second

		updatedData, err := json.MarshalIndent(pomodoro, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal updated pomodoro: %w", err)
		}

		if err := os.WriteFile(f.pomodoroFile, updatedData, filePermissions); err != nil {
			return fmt.Errorf("failed to write updated pomodoro file: %w", err)
		}

		return nil
	})

	return pomodoro, err
}

// DeletePomodoro deletes the pomodoro session file if the ID matches the current session.
func (f *FileStorage) DeletePomodoro(id string) error {
	return f.withFileLock(func() error {
		if _, err := os.Stat(f.pomodoroFile); os.IsNotExist(err) {
			return nil
		}

		data, err := os.ReadFile(f.pomodoroFile)
		if err != nil {
			return fmt.Errorf("failed to read pomodoro file: %w", err)
		}

		if len(data) == 0 {
			return nil
		}

		var p storage.Pomodoro
		if unmarshalErr := json.Unmarshal(data, &p); unmarshalErr != nil {
			return fmt.Errorf("failed to unmarshal pomodoro: %w", unmarshalErr)
		}

		if p.ID != id {
			return nil
		}

		if err := os.Remove(f.pomodoroFile); err != nil {
			return fmt.Errorf("failed to delete pomodoro file: %w", err)
		}
		return nil
	})
}

// SaveTask persists a task to the tasks file.
func (f *FileStorage) SaveTask(task *storage.Task) error {
	return f.withFileLock(func() error {
		tasks, err := f.readTasks()
		if err != nil {
			return err
		}

		found := false
		for i, t := range tasks {
			if t.ID == task.ID {
				tasks[i] = task
				found = true
				break
			}
		}

		if !found {
			tasks = append(tasks, task)
		}

		return f.writeTasks(tasks)
	})
}

// GetTasks retrieves all tasks.
func (f *FileStorage) GetTasks() ([]*storage.Task, error) {
	var tasks []*storage.Task

	err := f.withFileLock(func() error {
		var err error
		tasks, err = f.readTasks()
		return err
	})

	return tasks, err
}

// GetTaskByID retrieves a specific task by ID.
func (f *FileStorage) GetTaskByID(id string) (*storage.Task, error) {
	var foundTask *storage.Task

	err := f.withFileLock(func() error {
		tasks, err := f.readTasks()
		if err != nil {
			return err
		}

		for _, task := range tasks {
			if task.ID == id {
				foundTask = task
				return nil
			}
		}

		return fmt.Errorf("task with ID %s not found", id)
	})

	return foundTask, err
}

// UpdateTask updates an existing task.
func (f *FileStorage) UpdateTask(task *storage.Task) error {
	return f.withFileLock(func() error {
		tasks, err := f.readTasks()
		if err != nil {
			return err
		}

		found := false
		for i, t := range tasks {
			if t.ID == task.ID {
				tasks[i] = task
				found = true
				break
			}
		}

		if !found {
			return fmt.Errorf("task with ID %s not found", task.ID)
		}

		return f.writeTasks(tasks)
	})
}

// DeleteTask removes a task by ID from the tasks file.
func (f *FileStorage) DeleteTask(id string) error {
	return f.withFileLock(func() error {
		tasks, err := f.readTasks()
		if err != nil {
			return err
		}

		foundIndex := -1
		for i, task := range tasks {
			if task.ID == id {
				foundIndex = i
				break
			}
		}

		if foundIndex == -1 {
			return fmt.Errorf("task with ID %s not found", id)
		}

		tasks = append(tasks[:foundIndex], tasks[foundIndex+1:]...)

		return f.writeTasks(tasks)
	})
}

func (f *FileStorage) readTasks() ([]*storage.Task, error) {
	if _, err := os.Stat(f.tasksFile); os.IsNotExist(err) {
		return make([]*storage.Task, 0), nil
	}

	data, err := os.ReadFile(f.tasksFile)
	if err != nil {
		return nil, fmt.Errorf("failed to read tasks file: %w", err)
	}

	if len(data) == 0 {
		return make([]*storage.Task, 0), nil
	}

	var tasks []*storage.Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, fmt.Errorf("failed to unmarshal tasks: %w", err)
	}

	return tasks, nil
}

func (f *FileStorage) writeTasks(tasks []*storage.Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal tasks: %w", err)
	}

	if err := os.WriteFile(f.tasksFile, data, filePermissions); err != nil {
		return fmt.Errorf("failed to write tasks file: %w", err)
	}

	return nil
}
