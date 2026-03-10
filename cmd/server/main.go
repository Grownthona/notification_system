package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"catena/notification-system/internal/api/handlers"
	"catena/notification-system/internal/config"
	"catena/notification-system/internal/infrastructure/persistence/mysql"
	"catena/notification-system/internal/infrastructure/queue/rabbitmq"
)

func main() {
	cfg, err := config.LoadConfig("../../configs/.env")
	if err != nil {
		log.Fatal("Error loading config:", err)
	}

	db, err := mysql.ConnectMySQL()
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	fmt.Println("Connected to Database!")

	rmq, ch, err := rabbitmq.ConnectRabbitMQ()
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	log.Println("Connected to RabbitMQ")
	defer rmq.Close()

	if err := rabbitmq.SetupQueues(ch); err != nil {
		log.Fatalf("Queue setup failed: %v", err)
	}

	// Create a background context that can be cancelled
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		log.Println("Starting background publisher...")
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := rabbitmq.PublishPendingNotifications(ctx, db, rmq, ch); err != nil {
					log.Printf("Publisher error: %v", err)
				}
			}
		}
	}()

	http.HandleFunc("/api/notifications", func(w http.ResponseWriter, r *http.Request) {
		handlers.CreateNotificationHandler(db, w, r)
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Notification System API is running!")
	})

	server := &http.Server{
		Addr: ":" + cfg.ServerPort,
	}

	go func() {
		log.Printf("Server running on :%s", cfg.ServerPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server listen error: %v", err)
		}
	}()

	// Graceful shutdown
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	<-shutdown
	log.Println("Shutting down...")

	// Cancel background processes first
	cancel()

	// Shutdown HTTP server with timeout
	ctxShut, cancelShut := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShut()
	if err := server.Shutdown(ctxShut); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}

	if err := db.Close(); err != nil {
		log.Printf("DB close error: %v", err)
	}

	log.Println("Shutdown complete")
}
