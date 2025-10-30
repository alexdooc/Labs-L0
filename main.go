package main

import (
	"log"
	"time"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func createStaticFolders() error {
    folders := []string{
        "static/css",
        "static/js", 
        "static/templates",
    }
    
    for _, folder := range folders {
        if err := os.MkdirAll(folder, 0755); err != nil {
            return fmt.Errorf("failed to create folder %s: %v", folder, err)
        }
    }
    return nil
}

func main() {
	config := struct {
		DBConnStr    string
		NATSClusterID string
		NATSClientID  string
		NATSURL       string
		NATSSubject   string
		HTTPAddr      string
	}{
		DBConnStr:     "host=localhost user=postgres password=postgres dbname=orders port=5432 sslmode=disable",
		NATSClusterID: "test-cluster",
		NATSClientID:  "order-service",
		NATSURL:       "nats://localhost:4222",
		NATSSubject:   "orders",
		HTTPAddr:      ":8080",
	}

	// Инициализация бд
	db, err := NewDB(config.DBConnStr)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Init(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Инициализация кэша
	cache := NewCache()

	// Восстановление кэша из бд
	log.Println("Restoring cache from database...")
	orders, err := db.LoadAllOrders()
	if err != nil {
		log.Printf("Error loading orders from DB: %v", err)
	} else {
		cache.Restore(orders)
		log.Printf("Restored %d orders to cache", len(orders))
	}

	// Инициализация NATS подписчика
	natsSub := NewNATSSubscriber(
		config.NATSClusterID,
		config.NATSClientID,
		config.NATSURL,
		config.NATSSubject,
		cache,
		db,
	)

	if err := natsSub.Subscribe(); err != nil {
		log.Fatalf("Failed to subscribe to NATS: %v", err)
	}

	if err := createStaticFolders(); err != nil {
		log.Printf("Warning: Failed to create static folders: %v", err)
	}

	// Запуск HTTP сервера
	server := NewServer(cache)
	go func() {
		if err := server.Start(config.HTTPAddr); err != nil {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	log.Printf("Service started successfully. HTTP server listening on %s", config.HTTPAddr)

	go func() {
		time.Sleep(2 * time.Second)
		publishTest()
	}()

	// Ожидание сигнала завершения
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Shutting down...")
}