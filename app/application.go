package app

import (
	"auth-service/config"
	db "auth-service/config/db"
	"auth-service/controller"
	repo "auth-service/db/repository"
	"auth-service/router"
	"auth-service/services"
	"fmt"
	"net/http"
	"time"
)

type Application struct {
	Config Config
	Store  repo.Storage
}

type Config struct {
	Address   string
	JWTSecret []byte
}

func NewConfig() (*Config, error) {
	secret, err := config.GetJWTSecret()
	if err != nil {
		return nil, err
	}
	port := config.GetString("PORT")

	return &Config{
		Address:   port,
		JWTSecret: secret,
	}, nil
}

func NewApplication(cfg Config) *Application {
	return &Application{Config: cfg, Store: *repo.NewStorage()}
}

func (app *Application) Run() error {

	db, _ := db.CreateDB()
	ur := repo.NewUserRepo(db)
	us := services.NewUserService(ur, app.Config.JWTSecret)
	uc := controller.NewUserController(us)
	_ur := router.NewUserRouter(uc, app.Config.JWTSecret, "http://localhost:5005")

	server := http.Server{
		Addr:         app.Config.Address,
		Handler:      router.SetupRouter(_ur),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  5 * time.Second,
	}
	fmt.Println("Starting server on", app.Config.Address)
	return server.ListenAndServe()
}
