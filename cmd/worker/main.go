package main

import (
	"context"
	"log"
	"menu-parser/internal/infra/broker"
	"menu-parser/internal/infra/google"
	"menu-parser/internal/service"
	"menu-parser/internal/store/mongo"
	"os"
	"os/signal"
	"syscall"
	"time"

	// "menu-parser/internal/store/mongo"

	"github.com/joho/godotenv"
)

func main() {
	sheetsService, err := google.NewSheetsService()
	if err != nil {
		log.Fatal(err.Error())
	}

	err = godotenv.Load()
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

	workerService := service.NewWorkerService(mongoStore, sheetsService)

	ch, closeConn := broker.Connect()
	defer func() {
		ch.Close()
		closeConn()
	}()
	consumer := broker.NewConsumer(workerService)

	// Channel to listen for interrupt signals
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Start consumer in a goroutine
	go func() {
		log.Println("Starting worker...")
		consumer.Listen(ch)
	}()

	// Wait for interrupt signal
	<-quit
	log.Println("Shutdown signal received...")

	// Create a context with timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Close connections
	log.Println("Closing database connections...")
	if err := mongoStore.Client.Disconnect(ctx); err != nil {
		log.Printf("Error closing MongoDB connection: %v", err)
	}

	log.Println("Closing RabbitMQ connections...")
	ch.Close()
	closeConn()

	log.Println("Worker exited gracefully")

}
