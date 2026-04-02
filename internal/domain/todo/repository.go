package todo

import (
	"context"
	"database/sql"
	"errors"
)

var ErrTodoNotFound = errors.New("todo not found")

type TodoRepository interface {
	FindAll(ctx context.Context, f TodoFilter) ([]Todo, error)
	FindById(ctx context.Context, id int) (Todo, error)
	Create(ctx context.Context, t Todo) (Todo, error)
	Update(ctx context.Context, t Todo) (Todo, error)
	Delete(ctx context.Context, id int) error
}

type todoRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *todoRepository {
	return &todoRepository{db}
}

func (r *todoRepository) FindAll(ctx context.Context, f TodoFilter) ([]Todo, error) {
	query := `
		SELECT id, task, is_done, created_at, updated_at 
		FROM todos WHERE 1=1
	`
	args := []any{}

	if f.IsDone != nil {
		query += " AND is_done = ?"
		args = append(args, *f.IsDone)
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	todos := make([]Todo, 0)

	for rows.Next() {
		var t Todo
		if err := rows.Scan(&t.ID, &t.Task, &t.IsDone, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return todos, nil
}

func (r *todoRepository) FindById(ctx context.Context, id int) (Todo, error) {
	q := `
		SELECT id, task, is_done, created_at, updated_at
		FROM todos
		WHERE id = ?
	`
	var t Todo
	err := r.db.QueryRowContext(ctx, q, id).Scan(&t.ID, &t.Task, &t.IsDone, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return Todo{}, ErrTodoNotFound
		}
		return Todo{}, err
	}
	return t, nil
}

func (r *todoRepository) Create(ctx context.Context, t Todo) (Todo, error) {
	q := `
	 	INSERT INTO todos (task, is_done)
		VALUES (?, ?)
	`
	result, err := r.db.ExecContext(ctx, q, t.Task, false)
	if err != nil {
		return Todo{}, err
	}

	id64, err := result.LastInsertId()
	if err != nil {
		return Todo{}, err
	}

	todo, err := r.FindById(ctx, int(id64))
	if err != nil {
		return Todo{}, err
	}

	return todo, nil
}

func (r *todoRepository) Update(ctx context.Context, t Todo) (Todo, error) {
	q := `
		UPDATE todos
		SET task = ?, is_done = ?
		WHERE id = ?
	`
	result, err := r.db.ExecContext(ctx, q, t.Task, t.IsDone, t.ID)
	if err != nil {
		return Todo{}, err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return Todo{}, err
	}
	if affected == 0 {
		return Todo{}, ErrTodoNotFound
	}

	todo, err := r.FindById(ctx, int(t.ID))
	if err != nil {
		return Todo{}, err
	}

	return todo, nil
}

func (r *todoRepository) Delete(ctx context.Context, id int) error {
	q := `
		DELETE FROM todos
		WHERE id = ?
	`

	result, err := r.db.ExecContext(ctx, q, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return ErrTodoNotFound
	}

	return nil
}
