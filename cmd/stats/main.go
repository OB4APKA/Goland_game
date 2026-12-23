package main

import (
	"log"
	"os"
	"underground/config"
	"underground/internal/bootstrap"
)

func main() {
	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		log.Fatal(err)
	}
	swaggerPath := os.Getenv("swaggerPath")
	if swaggerPath == "" {
		swaggerPath = "internal/pb/swagger/stats_api/stats.swagger.json"
	}
	if err := bootstrap.AppRunStats(cfg, swaggerPath); err != nil {
		log.Fatal(err)
	}
}
