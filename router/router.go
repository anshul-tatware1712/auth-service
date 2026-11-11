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
	chirouter.Use(middleware.RequestLogger)
	router.Register(chirouter)
	return chirouter
}
