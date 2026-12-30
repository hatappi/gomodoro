package conv

import (
	"github.com/hatappi/gomodoro/internal/domain"
	"github.com/hatappi/gomodoro/internal/graph/model"
)

// FromCoreTask converts a domain.Task to a model.Task.
func FromCoreTask(task *domain.Task) *model.Task {
	if task == nil {
		return nil
	}

	return &model.Task{
		ID:        task.ID,
		Title:     task.Title,
		CreatedAt: task.CreatedAt,
	}
}
