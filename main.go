package main

import (
	"log"

	"auth-service/app"
	"auth-service/config"
)

func main() {
	if err := config.Load(); err != nil {
		log.Fatal(err)
	}

	cfg, err := app.NewConfig()
	if err != nil {
		log.Fatal(err)
	}

	application := app.NewApplication(*cfg)
	if err := application.Run(); err != nil {
		log.Fatal(err)
	}
}
