package router

import (
	"AuthService/middleware"

	"github.com/go-chi/chi/v5"
)

type Router interface {
	Register(r chi.Router)
}

func SetupRouter(routers ...Router) *chi.Mux {
	chirouter := chi.NewRouter()
	chirouter.Use(middleware.CORS)
	chirouter.Use(middleware.RecoverPanics)
	chirouter.Use(middleware.RequestLogger)
	chirouter.Use(middleware.RateLimiter)

	for _, router := range routers {
		router.Register(chirouter)
	}
	return chirouter
}
