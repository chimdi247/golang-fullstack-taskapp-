package store

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/burakorkmez/react-go-tutorial/internal/models"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Runs against a REAL MongoDB. Skipped unless MONGODB_TEST_URI is set, e.g.
//
//	MONGODB_TEST_URI=mongodb://root:rootpassword@localhost:27017/?authSource=admin go test ./internal/store -run Mongo -v
//
// It uses a throw-away database that is dropped afterwards.
func TestMongoStoresIntegration(t *testing.T) {
	uri := os.Getenv("MONGODB_TEST_URI")
	if uri == "" {
		t.Skip("MONGODB_TEST_URI not set")
	}
	c, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := mongo.Connect(c, options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal(err)
	}
	defer client.Disconnect(c)

	db := client.Database("taskapp_test_" + primitive.NewObjectID().Hex())
	defer db.Drop(c)

	users, todos, err := NewMongo(c, db)
	if err != nil {
		t.Fatal(err)
	}

	// unique e-mail index
	alice := &models.User{Name: "Alice", Email: "alice@example.com", PasswordHash: "x"}
	if err := users.Create(c, alice); err != nil {
		t.Fatal(err)
	}
	if err := users.Create(c, &models.User{Name: "Dup", Email: "alice@example.com", PasswordHash: "x"}); err != ErrEmailTaken {
		t.Fatalf("expected ErrEmailTaken from the unique index, got %v", err)
	}
	bob := &models.User{Name: "Bob", Email: "bob@example.com", PasswordHash: "x"}
	_ = users.Create(c, bob)

	// reset token
	if err := users.SetResetToken(c, alice.ID.Hex(), "hash", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := users.FindByResetToken(c, "hash", time.Now()); err != nil {
		t.Fatalf("token not found: %v", err)
	}
	if _, err := users.FindByResetToken(c, "hash", time.Now().Add(2*time.Hour)); err != ErrNotFound {
		t.Fatalf("expired token found: %v", err)
	}
	if err := users.UpdatePassword(c, alice.ID.Hex(), "newhash"); err != nil {
		t.Fatal(err)
	}
	after, _ := users.FindByID(c, alice.ID.Hex())
	if after.PasswordHash != "newhash" || after.TokenVersion != 1 {
		t.Fatalf("unexpected user after reset: %+v", after)
	}
	if _, err := users.FindByResetToken(c, "hash", time.Now()); err != ErrNotFound {
		t.Fatal("reset token must be cleared")
	}

	// tasks are scoped by owner
	task := &models.Todo{UserID: alice.ID, Body: "alice only"}
	if err := todos.Create(c, task); err != nil {
		t.Fatal(err)
	}
	if list, _ := todos.List(c, bob.ID.Hex()); len(list) != 0 {
		t.Fatalf("bob sees alice's tasks: %+v", list)
	}
	if err := todos.SetCompleted(c, bob.ID.Hex(), task.ID.Hex(), true); err != ErrNotFound {
		t.Fatalf("bob updated alice's task: %v", err)
	}
	if err := todos.Delete(c, bob.ID.Hex(), task.ID.Hex()); err != ErrNotFound {
		t.Fatalf("bob deleted alice's task: %v", err)
	}
	if list, _ := todos.List(c, alice.ID.Hex()); len(list) != 1 || list[0].Completed {
		t.Fatalf("alice's task changed: %+v", list)
	}
	if err := todos.Delete(c, alice.ID.Hex(), task.ID.Hex()); err != nil {
		t.Fatal(err)
	}
}
