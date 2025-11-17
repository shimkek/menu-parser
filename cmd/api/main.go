package main

import (
	"context"
	"log"
	handlers "menu-parser/internal/http"
	"menu-parser/internal/infra/broker"
	"menu-parser/internal/service"
	"menu-parser/internal/store/mongo"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	// Initialize MongoDB store
	log.Println("Connecting to MongoDB...")
	mongoStore, err := mongo.NewMongoStore()
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}

	// Ensure indexes are created
	log.Println("Ensuring database indexes...")
	err = mongo.EnsureIndexes(mongoStore.Client)
	if err != nil {
		log.Printf("Failed to create indexes: %s", err)
	}

	// Initialize services
	apiService := service.NewApiService(mongoStore)

	// Initialize RabbitMQ connection
	ch, closeConn := broker.Connect()
	defer func() {
		ch.Close()
		closeConn()
	}()
	publisher := broker.NewPublisher(ch)

	// init handlers
	handlers := handlers.NewHandlers(apiService, publisher)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", handlers.HealthCheckHandler)

		r.Route("/parse", func(r chi.Router) {
			r.Post("/", handlers.CreateParsingTaskHandler)

			r.Get("/{task_id}", handlers.GetParsingTaskHandler)
		})

		r.Get("/menu/{menu_id}", handlers.GetMenuHandler)

		r.Patch("/products/{product_id}/status", handlers.UpdateProductStatusHandler)
	})

	// Create HTTP server
	server := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	// Channel to listen for interrupt signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Start server in a goroutine
	go func() {
		log.Println("Starting API server on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal
	<-quit
	log.Println("Shutdown signal received...")

	// Create a context with timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown the server gracefully
	log.Println("Shutting down server...")
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	// Close other connections
	log.Println("Closing database connections...")
	if err := mongoStore.Client.Disconnect(ctx); err != nil {
		log.Printf("Error closing MongoDB connection: %v", err)
	}

	log.Println("Closing RabbitMQ connections...")
	ch.Close()
	closeConn()

	log.Println("Server exited gracefully")
}
