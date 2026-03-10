package app

import (
	"context"
	"errors"
	"time"

	"github.com/jcasu/not-twitter/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

// UserService defines the use cases for user interactions.
type UserService interface {
	RegisterUser(ctx context.Context, username, email, password string) (*domain.User, error)
	AuthenticateUser(ctx context.Context, email, password string) (string, error)
	GetUser(ctx context.Context, id string) (*domain.User, error)
}

// TokenGenerator defines how we generate authentication tokens.
type TokenGenerator interface {
	Generate(user *domain.User) (string, error)
}

type userService struct {
	repo     domain.UserRepository
	tokenGen TokenGenerator
}

// NewUserService is a constructor that resolves dependencies.
func NewUserService(repo domain.UserRepository, tokenGen TokenGenerator) UserService {
	return &userService{
		repo:     repo,
		tokenGen: tokenGen,
	}
}

// RegisterUser registers a new user in the system.
func (s *userService) RegisterUser(ctx context.Context, username, email, password string) (*domain.User, error) {
	// Check if user already exists
	_, err := s.repo.GetByEmail(ctx, email)
	if err == nil {
		return nil, domain.ErrUserAlreadyExists
	}
	if !errors.Is(err, domain.ErrUserNotFound) {
		return nil, err
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hashed),
		CreatedAt:    time.Now().UTC(),
	}

	err = s.repo.Create(ctx, user)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// AuthenticateUser verifies user credentials and generates a token.
func (s *userService) AuthenticateUser(ctx context.Context, email, password string) (string, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "", ErrInvalidCredentials
	}

	return s.tokenGen.Generate(user)
}

// GetUser retrieves a user by their ID.
func (s *userService) GetUser(ctx context.Context, id string) (*domain.User, error) {
	return s.repo.GetByID(ctx, id)
}
