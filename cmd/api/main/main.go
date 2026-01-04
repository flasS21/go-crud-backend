package main

import (
	"log"

	"github.com/flasS21/go-crud-backend/internal/app"
	"github.com/flasS21/go-crud-backend/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	application, err := app.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	if err := application.Run(); err != nil {
		log.Fatal(err)
	}
}
