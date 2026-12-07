package main

import (
	"goquestion-gameapp/internal/config"
	"goquestion-gameapp/internal/database"
	"goquestion-gameapp/internal/router"
	"log"
)

func main() {
	cfg := config.Load()
	db := database.Connect(cfg.DatabaseURL)
	defer db.Close()
	r := router.Setup(db, cfg)
	log.Fatal(r.Start(":" + cfg.Port))
}
