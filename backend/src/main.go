package main

import (
	"food-label-backend/src/api"
	"food-label-backend/src/config"
	"food-label-backend/src/db"
	"food-label-backend/src/seed"
	"log"
)

func main() {
	cfg := config.Load()

	if err := db.Connect(cfg); err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}

	if err := db.Migrate(); err != nil {
		log.Fatalf("Database migration failed: %v", err)
	}

	if shouldSeed() {
		log.Println("Seeding database...")
		seed.Run(db.GetDB())
		log.Println("Seed completed")
	}

	router := api.SetupRouter()
	log.Printf("Server starting on %s", cfg.ServerAddr())
	if err := router.Run(cfg.ServerAddr()); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func shouldSeed() bool {
	return true
}
