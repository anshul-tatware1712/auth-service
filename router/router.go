package router

import (
	"auth-service/middleware"

	"github.com/go-chi/chi/v5"
)

type Router interface {
	Register(r chi.Router)
}

func SetupRouter(router Router) *chi.Mux {
	chirouter := chi.NewRouter()
	chirouter.Use(middleware.RecoverPanics)
	chirouter.Use(middleware.RequestLogger)
	chirouter.Use(middleware.RateLimiter)

	router.Register(chirouter)
	return chirouter
}
