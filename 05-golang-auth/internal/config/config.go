package config

import (
	"errors"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoURI    string
	MongoDBName string
	ServerPort  string
	JWTSecret   string
}

func LoadConfig() (Config, error) {
	_ = godotenv.Load(".env")

	cfg := Config{
		MongoURI:    strings.TrimSpace(os.Getenv("MONGO_URI")),
		MongoDBName: strings.TrimSpace(os.Getenv("MONGO_DB_NAME")),
		ServerPort:  strings.TrimSpace(os.Getenv("SERVER_PORT")),
		JWTSecret:   strings.TrimSpace(os.Getenv("JWT_SECRET")),
	}

	// error checks
	if cfg.MongoURI == "" {
		return Config{}, errors.New("no mongo URI provided")
	}
	if cfg.MongoDBName == "" {
		return Config{}, errors.New("no mongo db provided")
	}
	if cfg.ServerPort == "" {
		return Config{}, errors.New("no server port provided")
	}
	if cfg.JWTSecret == "" {
		return Config{}, errors.New("no jwt secret provided")
	}

	// return the loaded configuration
	return cfg, nil
}
