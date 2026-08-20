package main

import (
	"log"

	"web-novel-incubation/backend/internal/config"
	"web-novel-incubation/backend/internal/database"
	httpserver "web-novel-incubation/backend/internal/http"
	"web-novel-incubation/backend/internal/work"
)

func main() {
	cfg := config.Load()
	db, err := database.Open(cfg)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		log.Fatalf("migrate database: %v", err)
	}
	if cfg.SeedDemo {
		if err := database.SeedDemo(db); err != nil {
			log.Fatalf("seed demo data: %v", err)
		}
	}

	repository := work.NewRepository(db)
	service := work.NewService(repository)
	handler := work.NewHandler(service)
	router := httpserver.NewRouter(cfg, handler)

	log.Printf("API listening on %s", cfg.AppAddr)
	if err := router.Run(cfg.AppAddr); err != nil {
		log.Fatalf("run server: %v", err)
	}
}
