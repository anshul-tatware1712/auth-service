package main

import (
	"log"

	"AuthService/app"
	"AuthService/config"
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
