package main

import (
	"fmt"
	"log"
	"sociomile-backend/internal/config"
	"sociomile-backend/internal/entity"
	"sociomile-backend/pkg/database"
)

func main() {
	cfg := config.LoadConfig()
	db, err := database.NewMySQLConnection(cfg)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}

	var tenant entity.Tenant
	if err := db.First(&tenant, "name = ?", "Demo Corp").Error; err != nil {
		log.Fatalf("Tenant not found: %v", err)
	}

	fmt.Printf("TENANT_ID=%s\n", tenant.ID)
}
