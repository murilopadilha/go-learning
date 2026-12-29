package product

import (
	"context"
	"sort"
	"sync"
)

// MemoryRepository armazena produtos em memória (map).
// É a mesma ideia do user/memory.go — útil para testes e aprendizado,
// sem precisar de banco de dados real.
type MemoryRepository struct {
	mu       sync.RWMutex
	products map[string]Product
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{products: make(map[string]Product)}
}

func (r *MemoryRepository) Create(_ context.Context, p Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.products[p.ID] = p
	return nil
}

func (r *MemoryRepository) ByID(_ context.Context, id string) (Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.products[id]
	if !ok {
		return Product{}, ErrNotFound
	}
	return p, nil
}

func (r *MemoryRepository) List(_ context.Context) ([]Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Product, 0, len(r.products))
	for _, p := range r.products {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// DecrementStock faz a leitura do estoque, a validação e a escrita dentro
// de um único Lock — sem soltar o mutex entre os passos.
// Isso evita race condition: duas requisições simultâneas não conseguem
// passar na validação ao mesmo tempo para o mesmo produto.
func (r *MemoryRepository) DecrementStock(_ context.Context, id string, qty int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.products[id]
	if !ok {
		return ErrNotFound
	}
	if p.Stock < qty {
		return ErrOutOfStock
	}
	p.Stock -= qty
	r.products[id] = p
	return nil
}
