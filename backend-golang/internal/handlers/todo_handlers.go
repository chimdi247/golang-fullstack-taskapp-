package handlers

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/burakorkmez/react-go-tutorial/internal/models"
	"github.com/burakorkmez/react-go-tutorial/internal/store"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

const maxTodoRunes = 500

// ListTodos returns ONLY the caller's tasks.
//
// GET /api/todos
func (h *Handler) ListTodos(c *fiber.Ctx) error {
	todos, err := h.d.Todos.List(c.UserContext(), currentUser(c).ID.Hex())
	if err != nil {
		return err
	}
	return c.JSON(todos)
}

// CreateTodo creates a task owned by the caller. The owner always comes from the verified JWT, never from the body.
//
// POST /api/todos  {body}
func (h *Handler) CreateTodo(c *fiber.Ctx) error {
	var req struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(c.Body(), &req); err != nil {
		return fail(c, fiber.StatusBadRequest, "Invalid JSON body")
	}
	body := strings.TrimSpace(req.Body)
	if body == "" {
		return fail(c, fiber.StatusBadRequest, "Todo body cannot be empty")
	}
	if utf8.RuneCountInString(body) > maxTodoRunes {
		return fail(c, fiber.StatusBadRequest, "Todo body is too long (max 500 characters)")
	}

	todo := &models.Todo{UserID: currentUser(c).ID, Body: body}
	if err := h.d.Todos.Create(c.UserContext(), todo); err != nil {
		return err
	}
	return c.Status(fiber.StatusCreated).JSON(todo)
}

// UpdateTodo marks a task completed (or sets `completed` explicitly when the body contains it).
// Someone else's task answers 404, exactly like a task that does not exist.
//
// PATCH /api/todos/:id
func (h *Handler) UpdateTodo(c *fiber.Ctx) error {
	id := c.Params("id")
	if _, err := primitive.ObjectIDFromHex(id); err != nil {
		return fail(c, fiber.StatusBadRequest, "Invalid todo ID")
	}

	completed := true
	if len(c.Body()) > 0 {
		var req struct {
			Completed *bool `json:"completed"`
		}
		if err := json.Unmarshal(c.Body(), &req); err != nil {
			return fail(c, fiber.StatusBadRequest, "Invalid JSON body")
		}
		if req.Completed != nil {
			completed = *req.Completed
		}
	}

	if err := h.d.Todos.SetCompleted(c.UserContext(), currentUser(c).ID.Hex(), id, completed); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fail(c, fiber.StatusNotFound, "Todo not found")
		}
		return err
	}
	return c.JSON(fiber.Map{"success": true})
}

// DeleteTodo removes one of the caller's tasks.
//
// DELETE /api/todos/:id
func (h *Handler) DeleteTodo(c *fiber.Ctx) error {
	id := c.Params("id")
	if _, err := primitive.ObjectIDFromHex(id); err != nil {
		return fail(c, fiber.StatusBadRequest, "Invalid todo ID")
	}

	if err := h.d.Todos.Delete(c.UserContext(), currentUser(c).ID.Hex(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return fail(c, fiber.StatusNotFound, "Todo not found")
		}
		return err
	}
	return c.JSON(fiber.Map{"success": true})
}
