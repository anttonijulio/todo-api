package todo

import (
	"errors"
	"strings"
	"time"
)

type Todo struct {
	ID        int64     `json:"id"`
	Task      string    `json:"task"`
	IsDone    bool      `json:"is_done"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TodoFilter struct {
	IsDone *bool
}

type CreateTodoRequest struct {
	Task string `json:"task"`
}

type UpdateTodoRequest struct {
	Task   *string `json:"task"`
	IsDone *bool   `json:"is_done"`
}

func (r UpdateTodoRequest) Validate() error {
	if r.Task == nil && r.IsDone == nil {
		return errors.New("at least one of 'task' or 'is_done' must be provided")
	}

	if r.Task != nil {
		if strings.TrimSpace(*r.Task) == "" {
			return errors.New("task cannot be empty")
		}
	}

	return nil
}
