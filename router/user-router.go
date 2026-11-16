package router

import (
	"auth-service/controller"
	"auth-service/middleware"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type UserRouter struct {
	UserController *controller.UserController
	JWTSecret      []byte
	ProxyBaseURL   string
}

func NewUserRouter(uc *controller.UserController, jwtSecret []byte, proxyBaseURL string) Router {
	return &UserRouter{
		UserController: uc,
		JWTSecret:      jwtSecret,
		ProxyBaseURL:   proxyBaseURL,
	}
}

func (ur *UserRouter) Register(r chi.Router) {
	r.Post("/signup", ur.authHandler(ur.UserController.RegisterUser))
	r.Post("/login", ur.authHandler(ur.UserController.LoginUser))

	proxy := middleware.ProxyMiddleware(ur.ProxyBaseURL, "/user", nil)
	protectedProxy := middleware.AuthenticationMiddleware(ur.JWTSecret, proxy)
	proxyHandler := middleware.ErrorHandler(protectedProxy)
	r.Handle("/user", proxyHandler)
	r.Handle("/user/*", proxyHandler)
}

func (ur *UserRouter) authHandler(handler middleware.HandlerFunc) http.HandlerFunc {
	return middleware.ErrorHandler(middleware.AuthRequestValidator(handler))
}
