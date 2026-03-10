package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"catena/notification-system/internal/config"
	"catena/notification-system/internal/infrastructure/persistence/mysql"
	"catena/notification-system/internal/infrastructure/queue/rabbitmq"
)

func main() {
	_, err := config.LoadConfig("../../configs/.env")
	if err != nil {
		log.Fatal("Error loading config:", err)
	}

	db, err := mysql.ConnectMySQL()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Connected to MySQL")

	defer func() {
		log.Println("Closing DB connection")
		db.Close()
	}()

	rmq, ch, err := rabbitmq.ConnectRabbitMQ()
	if err != nil {
		log.Fatalf("RabbitMQ connection failed: %v", err)
	}
	log.Println("Connected to RabbitMQ")

	defer func() {
		log.Println("Closing RabbitMQ connection")
		ch.Close()
		rmq.Close()
	}()

	// Context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	rabbitmq.StartWorkers(ctx, &wg, db, rmq, 3) // Start 3 workers

	// Graceful shutdown listener
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	<-shutdown
	log.Println("Shutting down worker...")

	// Trigger cancellation
	cancel()

	// Wait for workers to finish with timeout
	c := make(chan struct{})
	go func() {
		wg.Wait()
		close(c)
	}()

	select {
	case <-c:
		log.Println("All workers finished.")
	case <-time.After(10 * time.Second):
		log.Println("Timeout waiting for workers to finish.")
	}

	log.Println("Shutdown complete")
}
