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
		swaggerPath = "internal/pb/swagger/game_api/game.swagger.json"
	}
	if err := bootstrap.AppRun(cfg, swaggerPath); err != nil {
		log.Fatal(err)
	}
}
