package app

import (
	"context"
	"fmt"
	"go-auth/internal/config"
	"go-auth/internal/db"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
)

type App struct {
	Config      config.Config
	MongoClient *mongo.Client
	DB          *mongo.Database
}

func New(ctx context.Context) (*App, error) {
	// 1. load env variables
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, err
	}

	// 2. connect to the db
	mongoStruct, err := db.Connect(ctx, cfg)
	if err != nil {
		return nil, err
	}

	// return the app with the configuration/db etc
	return &App{
		Config:      cfg,
		MongoClient: mongoStruct.Client,
		DB:          mongoStruct.DB,
	}, nil
}

func (app *App) Close(ctx context.Context) error {
	if app.MongoClient == nil {
		return nil
	}

	closeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := app.MongoClient.Disconnect(closeCtx); err != nil {
		return fmt.Errorf("could not disconnect app: %w", err)
	}

	return nil
}
