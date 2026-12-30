package domain

import "time"

// Task represents a task to work on.
// The JSON tags define the format of the storage file.
type Task struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
}
