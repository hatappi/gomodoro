package core

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/hatappi/gomodoro/internal/core/event"
	"github.com/hatappi/gomodoro/internal/domain"
	"github.com/hatappi/gomodoro/internal/storage"
)

// TaskService provides operations for managing tasks.
type TaskService struct {
	storage  storage.TaskStorage
	eventBus event.EventBus
}

// NewTaskService creates a new task service instance.
func NewTaskService(storage storage.TaskStorage, eventBus event.EventBus) *TaskService {
	return &TaskService{
		storage:  storage,
		eventBus: eventBus,
	}
}

// CreateTask creates a new task.
func (s *TaskService) CreateTask(_ context.Context, title string) (*domain.Task, error) {
	if title == "" {
		return nil, fmt.Errorf("task title cannot be empty")
	}

	task := &domain.Task{
		ID:        uuid.New().String(),
		Title:     title,
		CreatedAt: time.Now(),
	}

	if err := s.storage.SaveTask(task); err != nil {
		return nil, fmt.Errorf("failed to save task: %w", err)
	}

	s.publishTaskEvent(event.TaskCreated, task)

	return task, nil
}

// GetAllTasks retrieves all tasks.
func (s *TaskService) GetAllTasks() ([]*domain.Task, error) {
	tasks, err := s.storage.GetTasks()
	if err != nil {
		return nil, fmt.Errorf("failed to get tasks: %w", err)
	}

	return tasks, nil
}

// GetTaskByID retrieves a task by its ID.
func (s *TaskService) GetTaskByID(id string) (*domain.Task, error) {
	task, err := s.storage.GetTaskByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	return task, nil
}

// UpdateTask updates an existing task with the provided information.
func (s *TaskService) UpdateTask(_ context.Context, id string, title string) (*domain.Task, error) {
	task, err := s.storage.GetTaskByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}

	if title != "" {
		task.Title = title
	}

	if err := s.storage.UpdateTask(task); err != nil {
		return nil, fmt.Errorf("failed to update task: %w", err)
	}

	s.publishTaskEvent(event.TaskUpdated, task)

	return task, nil
}

// DeleteTask removes a task from storage by its ID.
func (s *TaskService) DeleteTask(_ context.Context, id string) error {
	task, err := s.storage.GetTaskByID(id)
	if err != nil {
		return fmt.Errorf("failed to get task: %w", err)
	}

	if err := s.storage.DeleteTask(id); err != nil {
		return fmt.Errorf("failed to delete task: %w", err)
	}

	s.publishTaskEvent(event.TaskDeleted, task)

	return nil
}

func (s *TaskService) publishTaskEvent(eventType event.EventType, t *domain.Task) {
	e := event.TaskEvent{
		Type:      eventType,
		Timestamp: time.Now(),
		ID:        t.ID,
		Title:     t.Title,
	}

	s.eventBus.Publish(e)
}
