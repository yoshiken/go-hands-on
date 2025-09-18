package main

import (
	"context"
	"log"

	"github.com/yoshiken/go-hands-on/internal/config"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Create Ent client
	client, err := cfg.NewEntClient()
	if err != nil {
		log.Fatalf("failed to create ent client: %v", err)
	}
	defer client.Close()

	// Run auto migration
	ctx := context.Background()
	if err := client.Schema.Create(ctx); err != nil {
		log.Fatalf("failed to create schema: %v", err)
	}

	log.Println("Schema migration completed successfully")
}