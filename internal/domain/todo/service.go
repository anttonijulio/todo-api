package todo

import (
	"context"
	"errors"
	"strings"
)

type TodoService struct {
	repo TodoRepository
}

func NewService(repo TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}

func (s *TodoService) FindAll(ctx context.Context, f TodoFilter) ([]Todo, error) {
	return s.repo.FindAll(ctx, f)
}

func (s *TodoService) FindById(ctx context.Context, id int) (Todo, error) {
	return s.repo.FindById(ctx, id)
}

func (s *TodoService) Create(ctx context.Context, req CreateTodoRequest) (Todo, error) {
	req.Task = strings.TrimSpace(req.Task)
	if req.Task == "" {
		return Todo{}, errors.New("task required")
	}

	return s.repo.Create(ctx, Todo{
		Task: req.Task,
	})
}

func (s *TodoService) Update(ctx context.Context, id int, req UpdateTodoRequest) (Todo, error) {
	if err := req.Validate(); err != nil {
		return Todo{}, err
	}

	todo, err := s.repo.FindById(ctx, id)
	if err != nil {
		return Todo{}, err
	}

	if req.Task != nil {
		task := strings.TrimSpace(*req.Task)
		if task == "" {
			return Todo{}, errors.New("task cannot be empty")
		}
		todo.Task = task
	}

	if req.IsDone != nil {
		todo.IsDone = *req.IsDone
	}

	return s.repo.Update(ctx, todo)
}

func (s *TodoService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}
