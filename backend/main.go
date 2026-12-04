package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"stockflow/backend/config"
	"stockflow/backend/controllers"
	"stockflow/backend/dao"
	"stockflow/backend/services"
)

func main() {
	pool, err := config.InitDB()
	if err != nil {
		log.Fatalf("database initialization error: %v", err)
	}
	defer pool.Close()

	productDAO := dao.NewProductDAO()(pool)
	orderDAO := dao.NewOrderDAO(pool)

	productService := services.NewProductService(pool, productDAO)
	orderService := services.NewOrderService(pool, orderDAO, productDAO)

	productController := controllers.NewProductController(productService)
	orderController := controllers.NewOrderController(orderService)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	mux.HandleFunc("GET /api/products", productController.ListProducts)
	mux.HandleFunc("POST /api/products", productController.CreateProduct)
	mux.HandleFunc("PUT /api/products/{id}", productController.UpdateProduct)
	mux.HandleFunc("DELETE /api/products/{id}", productController.DeleteProduct)
	mux.HandleFunc("POST /api/products/{id}/stock", productController.AdjustStock)
	mux.HandleFunc("GET /api/products/{id}/movements", productController.ListMovements)

	mux.HandleFunc("POST /api/orders", orderController.CreateOrder)
	mux.HandleFunc("POST /api/orders/{id}/cancel", orderController.CancelOrder)
	mux.HandleFunc("GET /api/orders/{id}", orderController.GetOrder)

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           corsMiddleware(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("listening on http://localhost:%s", port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
	log.Println("Server stopped")
}

func corsMiddleware(next http.Handler) http.Handler {
	allowedOrigin := os.Getenv("CORS_ALLOWED_ORIGIN")
	if allowedOrigin == "" {
		allowedOrigin = "http://localhost:5173"
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Idempotency-Key")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
