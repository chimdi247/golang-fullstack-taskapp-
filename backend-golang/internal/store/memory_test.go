package store

import (
	"context"
	"testing"
	"time"

	"github.com/burakorkmez/react-go-tutorial/internal/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var ctx = context.Background()

func TestMemoryUsersUniqueEmail(t *testing.T) {
	s := NewMemoryUsers()
	if err := s.Create(ctx, &models.User{Email: "a@b.com"}); err != nil {
		t.Fatal(err)
	}
	if err := s.Create(ctx, &models.User{Email: "a@b.com"}); err != ErrEmailTaken {
		t.Fatalf("expected ErrEmailTaken, got %v", err)
	}
}

func TestMemoryUsersResetTokenLifecycle(t *testing.T) {
	s := NewMemoryUsers()
	u := &models.User{Email: "a@b.com", PasswordHash: "old"}
	_ = s.Create(ctx, u)
	id := u.ID.Hex()

	if err := s.SetResetToken(ctx, id, "hash1", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := s.FindByResetToken(ctx, "hash1", time.Now()); err != nil {
		t.Fatalf("valid token not found: %v", err)
	}
	if _, err := s.FindByResetToken(ctx, "hash1", time.Now().Add(2*time.Hour)); err != ErrNotFound {
		t.Fatalf("expired token must not be found, got %v", err)
	}
	if _, err := s.FindByResetToken(ctx, "", time.Now()); err != ErrNotFound {
		t.Fatalf("empty token must not match, got %v", err)
	}

	if err := s.UpdatePassword(ctx, id, "new"); err != nil {
		t.Fatal(err)
	}
	after, _ := s.FindByID(ctx, id)
	if after.PasswordHash != "new" || after.TokenVersion != 1 {
		t.Fatalf("password/token version not updated: %+v", after)
	}
	if _, err := s.FindByResetToken(ctx, "hash1", time.Now()); err != ErrNotFound {
		t.Fatal("token must be single use")
	}
}

func TestMemoryTodosAreScopedToTheOwner(t *testing.T) {
	s := NewMemoryTodos()
	alice, bob := primitive.NewObjectID(), primitive.NewObjectID()

	a := &models.Todo{UserID: alice, Body: "alice task"}
	_ = s.Create(ctx, a)
	_ = s.Create(ctx, &models.Todo{UserID: bob, Body: "bob task"})

	list, _ := s.List(ctx, alice.Hex())
	if len(list) != 1 || list[0].Body != "alice task" {
		t.Fatalf("alice sees %+v", list)
	}
	if err := s.SetCompleted(ctx, bob.Hex(), a.ID.Hex(), true); err != ErrNotFound {
		t.Fatalf("bob must not update alice's task, got %v", err)
	}
	if err := s.Delete(ctx, bob.Hex(), a.ID.Hex()); err != ErrNotFound {
		t.Fatalf("bob must not delete alice's task, got %v", err)
	}
	if err := s.SetCompleted(ctx, alice.Hex(), a.ID.Hex(), true); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, alice.Hex(), a.ID.Hex()); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.List(ctx, alice.Hex()); len(list) != 0 {
		t.Fatalf("task not deleted: %+v", list)
	}
}
