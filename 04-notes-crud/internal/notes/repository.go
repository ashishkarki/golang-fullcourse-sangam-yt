package notes

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Repository : Repo is our data access layer where DB access happens
type Repository struct {
	coll *mongo.Collection
}

func NewRepo(db *mongo.Database) *Repository {
	return &Repository{
		coll: db.Collection("notes"),
	}
}

func (repo *Repository) CreateNote(ctx context.Context, createNoteRequest CreateNoteRequest) (Note, error) {
	// ctx above is parent context whereas childCtx below is child context with additional 5 secs
	childCtx, cancel := context.WithTimeout(ctx, 5*time.Second)

	defer cancel()

	newNoteResult, err := repo.coll.InsertOne(childCtx, createNoteRequest)
	if err != nil {
		return Note{}, fmt.Errorf("failed to insert note: %w", err)
	}

	now := time.Now().UTC()
	newlyCreatedNote := Note{
		ID:        newNoteResult.InsertedID.(primitive.ObjectID),
		Title:     createNoteRequest.Title,
		Content:   createNoteRequest.Content,
		Pinned:    createNoteRequest.Pinned,
		CreatedAt: now,
		UpdatedAt: now,
	}

	return newlyCreatedNote, nil
}

func (repo *Repository) List(ctx context.Context) ([]Note, error) {
	childCtx, cancel := context.WithTimeout(ctx, 5*time.Second)

	defer cancel()

	cursor, err := repo.coll.Find(childCtx, bson.M{})
	if err != nil {
		return nil, fmt.Errorf("failed to list notes: %w", err)
	}

	// the cursor must be closed after usage: avoid any kind of leaks
	defer cursor.Close(childCtx)

	// empty (non-nil) slice so JSON returns [] instead of null
	notes := []Note{}
	if err := cursor.All(childCtx, &notes); err != nil {
		return nil, fmt.Errorf("failed to list notes: %w", err)
	}

	return notes, nil
}

func (repo *Repository) GetNote(ctx context.Context, id primitive.ObjectID) (Note, error) {
	childCtx, cancel := context.WithTimeout(ctx, 5*time.Second)

	defer cancel()

	filter, note := bson.M{"_id": id}, Note{}

	err := repo.coll.FindOne(childCtx, filter, options.FindOne()).Decode(&note)
	if err != nil {
		return Note{}, fmt.Errorf("failed to find note: %w", err)
	}

	return note, nil
}

func (repo *Repository) UpdateNote(ctx context.Context, idToUpdate primitive.ObjectID, req UpdateNoteRequest) (Note, error) {
	childCtx, cancel := context.WithTimeout(ctx, 5*time.Second)

	defer cancel()

	filter, updatedNote := bson.M{"_id": idToUpdate}, Note{}

	update := bson.M{
		"$set": bson.M{
			"title":     req.Title,
			"content":   req.Content,
			"pinned":    req.Pinned,
			"updatedAt": time.Now().UTC(),
		},
	}

	after := options.After
	opts := options.FindOneAndUpdateOptions{
		ReturnDocument: &after,
	}

	err := repo.coll.FindOneAndUpdate(childCtx, filter, update, &opts).Decode(&updatedNote)
	if err != nil {
		return Note{}, fmt.Errorf("failed to update note: %w", err)
	}

	return updatedNote, nil
}

func (repo *Repository) DeleteNote(ctx context.Context, idToDelete primitive.ObjectID) (bool, error) {
	childCtx, cancel := context.WithTimeout(ctx, 5*time.Second)

	defer cancel()

	filter := bson.M{"_id": idToDelete}

	resultOfDelete, err := repo.coll.DeleteOne(childCtx, filter)
	if err != nil {
		return false, fmt.Errorf("failed to delete note: %w", err)
	}

	if resultOfDelete.DeletedCount == 0 {
		return false, nil
	}

	return true, nil
}
