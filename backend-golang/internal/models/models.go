// Package models contains the persisted entities and their public (JSON) representations.
package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User is an account. PasswordHash and the reset-token fields never leave the server.
type User struct {
	ID           primitive.ObjectID `bson:"_id,omitempty"`
	Name         string             `bson:"name"`
	Email        string             `bson:"email"` // always lower-case; unique index
	PasswordHash string             `bson:"password_hash"`
	// TokenVersion is embedded in every JWT. Bumping it (password reset) invalidates all issued tokens.
	TokenVersion int `bson:"token_version"`
	// ResetTokenHash is the SHA-256 of the token e-mailed to the user (the token itself is never stored).
	ResetTokenHash    string    `bson:"reset_token_hash,omitempty"`
	ResetTokenExpires time.Time `bson:"reset_token_expires,omitempty"`
	CreatedAt         time.Time `bson:"created_at"`
	UpdatedAt         time.Time `bson:"updated_at"`
}

// PublicUser is what the API returns about an account.
type PublicUser struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"createdAt"`
}

// Public converts a User to its API representation.
func (u *User) Public() PublicUser {
	return PublicUser{ID: u.ID.Hex(), Name: u.Name, Email: u.Email, CreatedAt: u.CreatedAt}
}

// Todo is a task. UserID is the owner: every query is scoped by it, so users only ever see their own tasks.
type Todo struct {
	ID        primitive.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	UserID    primitive.ObjectID `json:"-" bson:"userId"`
	Completed bool               `json:"completed" bson:"completed"`
	Body      string             `json:"body" bson:"body"`
	CreatedAt time.Time          `json:"createdAt" bson:"created_at"`
}
