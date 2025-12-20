package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/skygenesisenterprise/github-enterprise/app/audit"
	"github.com/skygenesisenterprise/github-enterprise/app/config"
	"github.com/skygenesisenterprise/github-enterprise/app/github"
	"github.com/skygenesisenterprise/github-enterprise/app/platform"
	"github.com/skygenesisenterprise/github-enterprise/app/storage"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	privateKey, err := github.ParsePrivateKey(cfg.GitHub.PrivateKey)
	if err != nil {
		log.Fatalf("Failed to parse GitHub private key: %v", err)
	}

	db, err := storage.NewDB(cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	migrationSQL, err := os.ReadFile("app/storage/migrations/001_initial_schema.sql")
	if err != nil {
		log.Fatalf("Failed to read migration file: %v", err)
	}

	if err := db.RunMigration(string(migrationSQL)); err != nil {
		log.Fatalf("Failed to run database migration: %v", err)
	}

	_ = github.NewClient(cfg.GitHub.AppID, privateKey, cfg.GitHub.BaseURL)
	_ = audit.NewService(db)

	server := platform.NewServer(cfg, db)

	go func() {
		log.Printf("Starting Sky Genesis Enterprise server on port %s", cfg.Server.Port)
		if err := server.Start(); err != nil && err.Error() != "http: Server closed" {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	log.Printf("GitHub App ID: %d", cfg.GitHub.AppID)
	log.Printf("Database connected to %s:%d", cfg.Database.Host, cfg.Database.Port)
	log.Printf("Audit service initialized")
	log.Printf("Webhook endpoint: /webhook/github")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	if err := server.Shutdown(nil); err != nil {
		log.Printf("Error during server shutdown: %v", err)
	}

	log.Println("Server shutdown complete")
}
