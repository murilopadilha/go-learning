package product

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

var (
	ErrNotFound     = errors.New("product not found")
	ErrNameRequired = errors.New("name is mandatory")
	ErrOutOfStock   = errors.New("product out of stock")
)

// Repository define as operações de armazenamento para produtos.
// Qualquer struct que implemente esses métodos pode ser usada aqui (memória, banco, etc.)
type Repository interface {
	Create(ctx context.Context, p Product) error
	ByID(ctx context.Context, id string) (Product, error)
	List(ctx context.Context) ([]Product, error)
	// DecrementStock subtrai qty do estoque de forma atômica.
	// Retorna ErrOutOfStock se o estoque for insuficiente.
	DecrementStock(ctx context.Context, id string, qty int) error
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) List(ctx context.Context) ([]Product, error) {
	return s.repo.List(ctx)
}

func (s *Service) Get(ctx context.Context, id string) (Product, error) {
	return s.repo.ByID(ctx, id)
}

type CreateProductRequest struct {
	Name  string `json:"name"`
	Price int    `json:"price"`
	Stock int    `json:"stock"`
}

func (s *Service) Create(ctx context.Context, payload CreateProductRequest) (Product, error) {
	if payload.Name == "" {
		return Product{}, ErrNameRequired
	}

	newProduct := Product{
		ID:    uuid.New().String(),
		Name:  payload.Name,
		Price: payload.Price,
		Stock: payload.Stock,
	}

	if err := s.repo.Create(ctx, newProduct); err != nil {
		return Product{}, err
	}

	return newProduct, nil
}
