package router

import (
	"AuthService/controller"
	"AuthService/dto"
	"AuthService/middleware"

	"github.com/go-chi/chi/v5"
)

type AuthRouterConfig struct {
	Users     *controller.UserController
	OAuth     *controller.OAuthController
	JWTSecret []byte
}

type AuthRouter struct {
	AuthRouterConfig
}

func NewAuthRouter(cfg AuthRouterConfig) Router {
	return &AuthRouter{AuthRouterConfig: cfg}
}

func (ar *AuthRouter) public(handler middleware.HandlerFunc) middleware.HandlerFunc {
	return handler
}

func (ar *AuthRouter) Register(r chi.Router) {
	limited := r.With(middleware.AuthRateLimiter)
	limited.Post("/signup", middleware.ErrorHandler(ar.public(middleware.RegisterRequestValidator(ar.Users.RegisterUser))))
	limited.Post("/login", middleware.ErrorHandler(ar.public(middleware.AuthRequestValidator(ar.Users.LoginUser))))
	limited.Post("/refresh-token", middleware.ErrorHandler(ar.public(middleware.RequestValidator[dto.RefreshRequest](ar.Users.RefreshToken))))
	limited.Post("/logout", middleware.ErrorHandler(ar.public(middleware.RequestValidator[dto.RefreshRequest](ar.Users.LogoutUser))))
	limited.Get("/auth/google/login", middleware.ErrorHandler(ar.public(ar.OAuth.GoogleLogin)))
	limited.Get("/auth/google/callback", middleware.ErrorHandler(ar.public(ar.OAuth.GoogleCallback)))
}
