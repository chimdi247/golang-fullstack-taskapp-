package store

import (
	"context"
	"errors"
	"time"

	"github.com/burakorkmez/react-go-tutorial/internal/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoUsers is the MongoDB implementation of UserStore.
type MongoUsers struct{ coll *mongo.Collection }

// MongoTodos is the MongoDB implementation of TodoStore.
type MongoTodos struct{ coll *mongo.Collection }

// NewMongo wires both stores to a database and creates the indexes they rely on:
//   - users.email            unique  (registration race safety: two concurrent sign-ups cannot create two accounts)
//   - users.reset_token_hash sparse  (fast lookup of reset links)
//   - todos.userId                    (every task query is filtered by owner)
func NewMongo(ctx context.Context, db *mongo.Database) (*MongoUsers, *MongoTodos, error) {
	users := db.Collection("users")
	todos := db.Collection("todos")

	_, err := users.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "reset_token_hash", Value: 1}}, Options: options.Index().SetSparse(true)},
	})
	if err != nil {
		return nil, nil, err
	}
	_, err = todos.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "userId", Value: 1}, {Key: "created_at", Value: 1}},
	})
	if err != nil {
		return nil, nil, err
	}
	return &MongoUsers{coll: users}, &MongoTodos{coll: todos}, nil
}

func toObjectID(id string) (primitive.ObjectID, error) {
	oid, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return primitive.NilObjectID, ErrNotFound
	}
	return oid, nil
}

// ---------------------------------------------------------------- users

func (s *MongoUsers) Create(ctx context.Context, u *models.User) error {
	now := time.Now().UTC()
	u.CreatedAt, u.UpdatedAt = now, now
	res, err := s.coll.InsertOne(ctx, u)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return ErrEmailTaken
		}
		return err
	}
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		u.ID = oid
	}
	return nil
}

func (s *MongoUsers) findOne(ctx context.Context, filter bson.M) (*models.User, error) {
	var u models.User
	if err := s.coll.FindOne(ctx, filter).Decode(&u); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &u, nil
}

func (s *MongoUsers) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	return s.findOne(ctx, bson.M{"email": email})
}

func (s *MongoUsers) FindByID(ctx context.Context, id string) (*models.User, error) {
	oid, err := toObjectID(id)
	if err != nil {
		return nil, err
	}
	return s.findOne(ctx, bson.M{"_id": oid})
}

func (s *MongoUsers) SetResetToken(ctx context.Context, userID, tokenHash string, expires time.Time) error {
	oid, err := toObjectID(userID)
	if err != nil {
		return err
	}
	res, err := s.coll.UpdateOne(ctx, bson.M{"_id": oid}, bson.M{"$set": bson.M{
		"reset_token_hash":    tokenHash,
		"reset_token_expires": expires.UTC(),
		"updated_at":          time.Now().UTC(),
	}})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *MongoUsers) FindByResetToken(ctx context.Context, tokenHash string, now time.Time) (*models.User, error) {
	if tokenHash == "" {
		return nil, ErrNotFound
	}
	return s.findOne(ctx, bson.M{
		"reset_token_hash":    tokenHash,
		"reset_token_expires": bson.M{"$gt": now.UTC()},
	})
}

func (s *MongoUsers) UpdatePassword(ctx context.Context, userID, passwordHash string) error {
	oid, err := toObjectID(userID)
	if err != nil {
		return err
	}
	res, err := s.coll.UpdateOne(ctx, bson.M{"_id": oid}, bson.M{
		"$set":   bson.M{"password_hash": passwordHash, "updated_at": time.Now().UTC()},
		"$unset": bson.M{"reset_token_hash": "", "reset_token_expires": ""},
		"$inc":   bson.M{"token_version": 1},
	})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

// ---------------------------------------------------------------- todos

func (s *MongoTodos) List(ctx context.Context, userID string) ([]models.Todo, error) {
	oid, err := toObjectID(userID)
	if err != nil {
		return nil, err
	}
	cursor, err := s.coll.Find(ctx, bson.M{"userId": oid}, options.Find().SetSort(bson.D{{Key: "created_at", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	todos := []models.Todo{}
	if err := cursor.All(ctx, &todos); err != nil {
		return nil, err
	}
	return todos, nil
}

func (s *MongoTodos) Create(ctx context.Context, t *models.Todo) error {
	t.CreatedAt = time.Now().UTC()
	res, err := s.coll.InsertOne(ctx, t)
	if err != nil {
		return err
	}
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		t.ID = oid
	}
	return nil
}

func (s *MongoTodos) SetCompleted(ctx context.Context, userID, todoID string, completed bool) error {
	uid, err := toObjectID(userID)
	if err != nil {
		return err
	}
	tid, err := toObjectID(todoID)
	if err != nil {
		return err
	}
	// the owner is part of the filter: another user's task simply does not match
	res, err := s.coll.UpdateOne(ctx, bson.M{"_id": tid, "userId": uid}, bson.M{"$set": bson.M{"completed": completed}})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *MongoTodos) Delete(ctx context.Context, userID, todoID string) error {
	uid, err := toObjectID(userID)
	if err != nil {
		return err
	}
	tid, err := toObjectID(todoID)
	if err != nil {
		return err
	}
	res, err := s.coll.DeleteOne(ctx, bson.M{"_id": tid, "userId": uid})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}
