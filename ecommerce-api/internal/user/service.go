package user

import (
	"context"
	"github.com/google/uuid"
)

// business logic
type Repository interface {
	Create(ctx context.Context, u User) error
	ByID(ctx context.Context, id string) (User, error)
	List(ctx context.Context) ([]User, error)
}

type Service struct {
	repo Repository // <- DI
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}
func (s *Service) Get(ctx context.Context, id string) (User, error) {
	return s.repo.ByID(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]User, error) {
	return s.repo.List(ctx)
}

func (s *Service) Create(ctx context.Context, payload CreateUserRequest) (User, error) {
	// payload validation
	// repo.Create()

	if payload.Name == "" {
		return User{}, ErrNameRequired
	}

	newID := uuid.New().String()
	newUser := User{
		ID:   newID,
		Name: payload.Name,
	}

	s.repo.Create(ctx, newUser)

	return newUser, nil
}
