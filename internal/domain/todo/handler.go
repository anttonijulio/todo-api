package todo

import (
	"context"
	"encoding/json"
	"net/http"
	"pustaka-api/internal/httpx"
	"strconv"
	"strings"
	"time"
)

type TodoHandler struct {
	srv *TodoService
}

func NewHandler(srv *TodoService) *TodoHandler {
	return &TodoHandler{srv: srv}
}

func (h *TodoHandler) Todos(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	switch r.Method {
	case http.MethodGet:
		h.handleFindAll(ctx, w, r)
	case http.MethodPost:
		h.handleCreate(ctx, w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *TodoHandler) TodoByID(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	idStr := strings.TrimPrefix(r.URL.Path, "/todos/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}

	switch r.Method {
	case http.MethodGet:
		h.handleFindByID(ctx, w, id)
	case http.MethodPut:
		h.handleUpdate(ctx, w, r, id)
	case http.MethodDelete:
		h.handleDelete(ctx, w, id)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *TodoHandler) handleFindAll(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	var filter TodoFilter

	if v := query.Get("is_done"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, "invalid is_done, must be true/false or 1/0", []Todo{})
			return
		}
		filter.IsDone = &b
	}

	todos, err := h.srv.FindAll(ctx, filter)

	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, "success fetch todos", todos)
}

func (h *TodoHandler) handleCreate(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	var req CreateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	todo, err := h.srv.Create(ctx, req)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, "success create todo", todo)
}

func (h *TodoHandler) handleFindByID(ctx context.Context, w http.ResponseWriter, id int) {
	todo, err := h.srv.FindById(ctx, id)
	if err != nil {
		if err == ErrTodoNotFound {
			httpx.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, "success fetch todo", todo)
}

func (h *TodoHandler) handleUpdate(ctx context.Context, w http.ResponseWriter, r *http.Request, id int) {
	var req UpdateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid payload")
		return
	}

	todo, err := h.srv.Update(ctx, id, req)
	if err != nil {
		if err == ErrTodoNotFound {
			httpx.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		httpx.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, "success update todo", todo)
}

func (h *TodoHandler) handleDelete(ctx context.Context, w http.ResponseWriter, id int) {
	err := h.srv.Delete(ctx, id)
	if err != nil {
		if err == ErrTodoNotFound {
			httpx.WriteError(w, http.StatusNotFound, err.Error())
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, err.Error())
		return
	}
	httpx.WriteJSON(w, http.StatusOK, "success delete todo", nil)
}
