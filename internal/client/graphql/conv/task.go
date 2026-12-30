package conv

import (
	gqlgen "github.com/hatappi/gomodoro/internal/client/graphql/generated"
	"github.com/hatappi/gomodoro/internal/domain"
)

// ToCoreTask converts a GraphQL Task to a core Task.
func ToCoreTask(task gqlgen.TaskDetails) *domain.Task {
	return &domain.Task{
		ID:        task.Id,
		Title:     task.Title,
		CreatedAt: task.CreatedAt,
	}
}
