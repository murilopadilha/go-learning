package order

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/murilopadilha/go-learning/ecommerce-api/internal/product"
)

// Repository define o que qualquer armazenamento de pedidos precisa implementar.
type Repository interface {
	Create(ctx context.Context, o Order) error
	ByID(ctx context.Context, id string) (Order, error)
	List(ctx context.Context) ([]Order, error)
}

type Service struct {
	repo        Repository
	productRepo product.Repository // usado para validar estoque e preço
}

// NewService agora recebe também o productRepo para poder consultar produtos.
func NewService(repo Repository, productRepo product.Repository) *Service {
	return &Service{
		repo:        repo,
		productRepo: productRepo,
	}
}

func (s *Service) List(ctx context.Context) ([]Order, error) {
	return s.repo.List(ctx)
}

func (s *Service) Get(ctx context.Context, id string) (Order, error) {
	return s.repo.ByID(ctx, id)
}

func (s *Service) Place(ctx context.Context, payload PlaceOrderRequest) (Order, error) {
	if payload.CustomerID == "" {
		return Order{}, ErrCustomerRequired
	}

	orderID := uuid.New().String()

	items := make([]OrderItem, len(payload.Items))
	for i, input := range payload.Items {
		if input.Quantity <= 0 {
			return Order{}, ErrInvalidQuantity
		}

		// Busca o produto para pegar o preço e confirmar que existe.
		// A validação de estoque será feita atomicamente no DecrementStock.
		p, err := s.productRepo.ByID(ctx, input.ProductID)
		if err != nil {
			return Order{}, fmt.Errorf("product %s: %w", input.ProductID, err)
		}

		items[i] = OrderItem{
			ID:        uuid.New().String(),
			ProductID: input.ProductID,
			Quantity:  input.Quantity,
			UnitPrice: p.Price,
			OrderID:   orderID,
			CreatedAt: time.Now().UTC(),
		}
	}

	newOrder := Order{
		ID:         orderID,
		Status:     StatusPending,
		CustomerID: payload.CustomerID,
		Items:      items,
		CreatedAt:  time.Now().UTC(),
	}

	if err := s.repo.Create(ctx, newOrder); err != nil {
		return Order{}, err
	}

	// DecrementStock faz leitura + validação + escrita em um único Lock.
	// Se duas requisições chegarem ao mesmo tempo, uma vai passar e a outra
	// vai receber ErrOutOfStock — sem risco de estoque negativo.
	for _, item := range newOrder.Items {
		if err := s.productRepo.DecrementStock(ctx, item.ProductID, item.Quantity); err != nil {
			return Order{}, fmt.Errorf("product %s: %w", item.ProductID, err)
		}
	}

	return newOrder, nil
}
