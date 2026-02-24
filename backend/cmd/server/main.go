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

	"github.com/commandplane/backend/internal/api"
	"github.com/commandplane/backend/internal/config"
	"github.com/commandplane/backend/internal/db"
	dockerclient "github.com/commandplane/backend/internal/docker"
)

func main() {
	cfg := config.Load()

	// Initialize database
	database, err := db.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	// Run migrations
	if err := runMigrations(database); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize Docker client
	dockerClient, err := dockerclient.NewClient()
	if err != nil {
		log.Printf("Warning: Docker client not available: %v", err)
		dockerClient = nil
	}

	// Initialize router
	router := api.NewRouter(cfg, database, dockerClient)

	// Start server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Printf("CommandPlane backend starting on port %s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Println("Server stopped")
}

func runMigrations(database *db.DB) error {
	// Try paths relative to where the binary is run from
	paths := []string{
		"internal/db/migrations/001_init.sql",
		"../../internal/db/migrations/001_init.sql",
		"/app/internal/db/migrations/001_init.sql",
	}

	var migrationSQL []byte
	var err error
	for _, p := range paths {
		migrationSQL, err = os.ReadFile(p)
		if err == nil {
			break
		}
	}

	if migrationSQL == nil {
		log.Printf("Warning: Could not read migration file, skipping migrations")
		return nil
	}

	_, err = database.Pool.Exec(context.Background(), string(migrationSQL))
	return err
}
