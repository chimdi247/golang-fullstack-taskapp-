// Package store defines the persistence interfaces and their MongoDB / in-memory implementations.
package store

import (
	"context"
	"errors"
	"time"

	"github.com/burakorkmez/react-go-tutorial/internal/models"
)

var (
	// ErrNotFound is returned when a record does not exist (or does not belong to the caller).
	ErrNotFound = errors.New("not found")
	// ErrEmailTaken is returned when registering an e-mail that already has an account.
	ErrEmailTaken = errors.New("email already registered")
)

// UserStore persists accounts.
type UserStore interface {
	Create(ctx context.Context, u *models.User) error
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	FindByID(ctx context.Context, id string) (*models.User, error)
	// SetResetToken stores the hash of a freshly issued reset token (replacing any previous one).
	SetResetToken(ctx context.Context, userID, tokenHash string, expires time.Time) error
	// FindByResetToken returns the user owning an unexpired token with this hash.
	FindByResetToken(ctx context.Context, tokenHash string, now time.Time) (*models.User, error)
	// UpdatePassword stores a new password hash, clears the reset token and bumps TokenVersion
	// (which invalidates every JWT issued before).
	UpdatePassword(ctx context.Context, userID, passwordHash string) error
}

// TodoStore persists tasks. Every method takes the owner's id: a user can never read or change someone else's task.
type TodoStore interface {
	List(ctx context.Context, userID string) ([]models.Todo, error)
	Create(ctx context.Context, t *models.Todo) error
	// SetCompleted returns ErrNotFound when the task does not exist OR belongs to another user.
	SetCompleted(ctx context.Context, userID, todoID string, completed bool) error
	// Delete returns ErrNotFound when the task does not exist OR belongs to another user.
	Delete(ctx context.Context, userID, todoID string) error
}
