package store

import (
	"context"
	"sync"
	"time"

	"github.com/burakorkmez/react-go-tutorial/internal/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// MemoryUsers is an in-memory UserStore for unit tests and quick local experiments (STORE=memory).
type MemoryUsers struct {
	mu    sync.Mutex
	users map[primitive.ObjectID]*models.User
}

// MemoryTodos is an in-memory TodoStore.
type MemoryTodos struct {
	mu    sync.Mutex
	todos []models.Todo
}

// NewMemoryUsers returns an empty MemoryUsers.
func NewMemoryUsers() *MemoryUsers {
	return &MemoryUsers{users: map[primitive.ObjectID]*models.User{}}
}

// NewMemoryTodos returns an empty MemoryTodos.
func NewMemoryTodos() *MemoryTodos { return &MemoryTodos{} }

func copyUser(u *models.User) *models.User {
	c := *u
	return &c
}

func (s *MemoryUsers) Create(_ context.Context, u *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.users {
		if existing.Email == u.Email {
			return ErrEmailTaken
		}
	}
	now := time.Now().UTC()
	u.ID = primitive.NewObjectID()
	u.CreatedAt, u.UpdatedAt = now, now
	s.users[u.ID] = copyUser(u)
	return nil
}

func (s *MemoryUsers) FindByEmail(_ context.Context, email string) (*models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, u := range s.users {
		if u.Email == email {
			return copyUser(u), nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryUsers) FindByID(_ context.Context, id string) (*models.User, error) {
	oid, err := toObjectID(id)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if u, ok := s.users[oid]; ok {
		return copyUser(u), nil
	}
	return nil, ErrNotFound
}

func (s *MemoryUsers) SetResetToken(_ context.Context, userID, tokenHash string, expires time.Time) error {
	oid, err := toObjectID(userID)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[oid]
	if !ok {
		return ErrNotFound
	}
	u.ResetTokenHash, u.ResetTokenExpires = tokenHash, expires.UTC()
	return nil
}

func (s *MemoryUsers) FindByResetToken(_ context.Context, tokenHash string, now time.Time) (*models.User, error) {
	if tokenHash == "" {
		return nil, ErrNotFound
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, u := range s.users {
		if u.ResetTokenHash == tokenHash && u.ResetTokenExpires.After(now) {
			return copyUser(u), nil
		}
	}
	return nil, ErrNotFound
}

func (s *MemoryUsers) UpdatePassword(_ context.Context, userID, passwordHash string) error {
	oid, err := toObjectID(userID)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.users[oid]
	if !ok {
		return ErrNotFound
	}
	u.PasswordHash = passwordHash
	u.ResetTokenHash, u.ResetTokenExpires = "", time.Time{}
	u.TokenVersion++
	return nil
}

func (s *MemoryTodos) List(_ context.Context, userID string) ([]models.Todo, error) {
	uid, err := toObjectID(userID)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []models.Todo{}
	for _, t := range s.todos {
		if t.UserID == uid {
			out = append(out, t)
		}
	}
	return out, nil
}

func (s *MemoryTodos) Create(_ context.Context, t *models.Todo) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	t.ID = primitive.NewObjectID()
	t.CreatedAt = time.Now().UTC()
	s.todos = append(s.todos, *t)
	return nil
}

func (s *MemoryTodos) SetCompleted(_ context.Context, userID, todoID string, completed bool) error {
	uid, err := toObjectID(userID)
	if err != nil {
		return err
	}
	tid, err := toObjectID(todoID)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.todos {
		if s.todos[i].ID == tid && s.todos[i].UserID == uid {
			s.todos[i].Completed = completed
			return nil
		}
	}
	return ErrNotFound
}

func (s *MemoryTodos) Delete(_ context.Context, userID, todoID string) error {
	uid, err := toObjectID(userID)
	if err != nil {
		return err
	}
	tid, err := toObjectID(todoID)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.todos {
		if s.todos[i].ID == tid && s.todos[i].UserID == uid {
			s.todos = append(s.todos[:i], s.todos[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}
