package user

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type Repo struct {
	col *mongo.Collection
}

func NewRepo(db *mongo.Database) *Repo {
	return &Repo{db.Collection("users")}
}

func (repo *Repo) FindByEmail(ctx context.Context, email string) (User, error) {
	email = strings.ToLower(email)

	var userWithThisEmail User

	err := repo.col.FindOne(ctx, bson.M{"email": email}).Decode(&userWithThisEmail)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return User{}, mongo.ErrNoDocuments
		}

		return User{}, fmt.Errorf("user with this email not found, %w", err)
	}

	return userWithThisEmail, nil
}

func (repo *Repo) CreateUser(ctx context.Context, user User) (User, error) {
	result, err := repo.col.InsertOne(ctx, user)
	if err != nil {
		return User{}, fmt.Errorf("error inserting user: %w", err)
	}

	insertedId, ok := result.InsertedID.(primitive.ObjectID)
	if !ok {
		return User{}, fmt.Errorf("error converting inserted id to string")
	}

	user.ID = insertedId
	return user, nil
}
