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

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	pool, err := config.InitDB()
	if err != nil {
		log.Fatalf("database initialization error: %v", err)
	}
	defer pool.Close()

	productDAO := dao.NewProductDAO(pool)
	ordersDAO := dao.NewOrderDAO(pool)

	productService := services.NewProductService(pool, productDAO)
	ordersService := services.NewOrderService(pool, ordersDAO, productDAO)

	productController := controllers.NewProductController(productService)
	ordersController := controllers.NewOrderController(ordersService)

	e := echo.New()

	allowedOrigin := os.Getenv("CORS_ALLOWED_ORIGIN")
	if allowedOrigin == "" {
		allowedOrigin = "http://localhost:5173"
	}

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{allowedOrigin},
		AllowMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders: []string{"Content-Type", "Authorization", "Idempotency-Key"},
	}))

	e.GET("/api/health", func(ec echo.Context) error {
		return ec.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})

	e.GET("/api/products", productController.ListProducts)
	e.POST("/api/products", productController.CreateProduct)
	e.POST("/api/products/:id/stock", productController.InsertStockProduct)
	e.PUT("/api/products/:id", productController.UpdateProduct)
	e.DELETE("/api/products/:id", productController.DeleteProduct)
	e.GET("/api/products/:id/movements", productController.ListMovementProducts)

	e.POST("/api/orders", ordersController.InsertSalesOrder)
	e.POST("/api/orders/:id/cancel", ordersController.CancelOrderSales)
	e.GET("/api/orders/:id", ordersController.DetailSalesOrder)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := &http.Server{
		Addr:              ":" + port,
		Handler:           e,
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
