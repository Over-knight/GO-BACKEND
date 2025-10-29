package main

import (
	"database/sql"
	"log"

	"go-backend/internal/api"
	"go-backend/internal/config"
	"go-backend/internal/server"
	"go-backend/internal/store"
	_ "github.com/lib/pq"
)

func main() {
	// Load configuration
	cfg := config.Load()
	log.Printf("Starting server on port %s", cfg.Port)

	// Connect to database
	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Test database connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}
	log.Println("Successfully connected to database")

	// Initialize store
	st := store.New(db)

	// Initialize API server
	apiServer := api.NewServer(st, cfg)

	// Setup routes
	router := server.SetupRoutes(apiServer)

	// Start server
	log.Printf("Server running at http://localhost:%s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
