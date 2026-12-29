package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/murilopadilha/go-learning/ecommerce-api/internal/order"
	"github.com/murilopadilha/go-learning/ecommerce-api/internal/product"
	"github.com/murilopadilha/go-learning/ecommerce-api/internal/user"
)

// entrypoint
// server setup
// lego building -> create our layers
// dependency inject

func main() {
	ctx := context.Background()

	// Camada de usuários: repositório -> serviço -> handler
	userRepo := user.NewMemoryRepository()
	userSvc := user.NewService(userRepo)
	userHandler := user.NewHandler(userSvc)

	// Camada de produtos: repositório -> serviço -> handler
	productRepo := product.NewMemoryRepository()
	productSvc := product.NewService(productRepo)
	productHandler := product.NewHandler(productSvc)

	// Camada de pedidos: repositório -> serviço -> handler
	orderRepo := order.NewMemoryRepository()
	orderSvc := order.NewService(orderRepo, productRepo) // productRepo compartilhado com order para validações
	ordersHandler := order.NewHandler(orderSvc)

	// Registra todas as rotas no multiplexer HTTP
	mux := http.NewServeMux()
	userHandler.Register(mux)
	productHandler.Register(mux)
	ordersHandler.Register(mux)

	// Seed: insere produtos iniciais na memória ao subir a API
	if err := product.Seed(ctx, productRepo); err != nil {
		log.Fatal(err)
	}

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Server is running on :8080")

	if err := srv.ListenAndServe(); err != nil {
		log.Fatal("Server failed to start", "error", err)
	}
}
