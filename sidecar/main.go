package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"anishelf-go/internal/db"
	"anishelf-go/internal/server"
)

func main() {
	dataDir := os.Getenv("ANISHELF_DATA_DIR")
	if dataDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			log.Fatal("cannot determine home directory:", err)
		}
		dataDir = filepath.Join(home, ".anishelf")
	}

	if err := os.MkdirAll(dataDir, 0755); err != nil {
		log.Fatal("cannot create data directory:", err)
	}

	dbPath := filepath.Join(dataDir, "anishelf.db")
	database, err := db.New(dbPath)
	if err != nil {
		log.Fatal("cannot open database:", err)
	}
	defer database.Close()

	srv := server.New(database)

	// Start server
	go func() {
		fmt.Println("AniShelf sidecar listening on", srv.Addr)
		if err := srv.ListenAndServe(); err != nil {
			log.Println("server:", err)
		}
	}()

	// Wait for shutdown signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("Shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}
