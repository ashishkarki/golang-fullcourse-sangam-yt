package user

import (
	"context"
	"errors"
	"fmt"
	"go-auth/internal/auth"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo      *Repo
	jwtSecret string
}

type RegisterInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginInput struct {
	RegisterInput
}

type AuthResult struct {
	Token string     `json:"token"`
	User  PublicUser `json:"user"`
}

func NewService(repo *Repo, jwtSecret string) *Service {
	return &Service{repo, jwtSecret}
}

func (service *Service) Register(ctx context.Context, input RegisterInput) (AuthResult, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	password := strings.ToLower(strings.TrimSpace(input.Password))

	if email == "" || password == "" {
		return AuthResult{}, errors.New("email or password is empty")
	}

	if len(password) < 6 {
		return AuthResult{}, errors.New("password is too short, should be at least 6 characters")
	}

	_, err := service.repo.FindByEmail(ctx, email)
	if err == nil {
		return AuthResult{}, errors.New("email already exists, try another one")
	}

	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return AuthResult{}, err
	}

	// password thingy => don't use plain pw but hash it correctly
	hashBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return AuthResult{}, fmt.Errorf("failed to hash password: %w", err)
	}

	now := time.Now().UTC()

	user := User{
		Email:        email,
		PasswordHash: string(hashBytes),
		Role:         "user",
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	createdUser, err := service.repo.CreateUser(ctx, user)
	if err != nil {
		return AuthResult{}, fmt.Errorf("failed to create user: %w", err)
	}

	token, err := auth.CreateToken(service.jwtSecret, createdUser.ID.Hex(), createdUser.Role)
	if err != nil {
		return AuthResult{}, fmt.Errorf("failed to create token: %w", err)
	}

	return AuthResult{
		Token: token,
		User:  ToPublicUser(createdUser),
	}, nil
}

func (service *Service) Login(ctx context.Context, input LoginInput) (AuthResult, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	password := strings.ToLower(strings.TrimSpace(input.Password))

	if email == "" || password == "" {
		return AuthResult{}, errors.New("email or password is empty")
	}

	// check if the user is present
	user, err := service.repo.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return AuthResult{}, errors.New("user with that email not found")
		}
		return AuthResult{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return AuthResult{}, errors.New("invalid credentials")
	}

	token, err := auth.CreateToken(service.jwtSecret, user.ID.Hex(), user.Role)
	if err != nil {
		return AuthResult{}, fmt.Errorf("failed to create token: %w", err)
	}

	return AuthResult{
		Token: token,
		User:  ToPublicUser(user),
	}, nil

}
