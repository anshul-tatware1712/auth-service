package router

import (
	"AuthService/controller"
	"AuthService/dto"
	"AuthService/middleware"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type UserRouterConfig struct {
	Users             *controller.UserController
	PermissionChecker middleware.PermissionChecker
	JWTSecret         []byte
}

type UserRouter struct {
	UserRouterConfig
}

func NewUserRouter(cfg UserRouterConfig) Router {
	return &UserRouter{UserRouterConfig: cfg}
}

func (ur *UserRouter) protected(permission string, handler middleware.HandlerFunc) http.HandlerFunc {
	handler = middleware.RequirePermission(ur.PermissionChecker, permission, handler)
	handler = middleware.AuthenticationMiddleware(ur.JWTSecret, handler)
	return middleware.ErrorHandler(handler)
}

func (ur *UserRouter) protectedSelf(permission string, handler middleware.HandlerFunc) http.HandlerFunc {
	handler = middleware.RequireSelfOrPermission(ur.PermissionChecker, permission, "userID", handler)
	handler = middleware.AuthenticationMiddleware(ur.JWTSecret, handler)
	return middleware.ErrorHandler(handler)
}

func protectedRequest[T any](ur *UserRouter, permission string, handler middleware.HandlerFunc) http.HandlerFunc {
	return ur.protected(permission, middleware.RequestValidator[T](handler))
}

func (ur *UserRouter) Register(r chi.Router) {
	r.Get("/users", ur.protected("user:read", ur.Users.ListUsers))
	r.Post("/users", protectedRequest[dto.CreateUserRequest](ur, "user:write", ur.Users.CreateUser))
	r.Get("/users/by-name", ur.protected("user:read", ur.Users.GetUserByName))
	r.Get("/users/by-email", ur.protected("user:read", ur.Users.GetUserByEmail))
	r.Get("/users/{userID}", ur.protectedSelf("user:read", ur.Users.GetUserByID))
	r.Put("/users/{userID}", ur.protectedSelf("user:write", middleware.RequestValidator[dto.UpdateUserRequest](ur.Users.UpdateUser)))
	r.Delete("/users/{userID}", ur.protected("user:delete", ur.Users.DeleteUser))
	r.Get("/users/{userID}/role", ur.protectedSelf("user:read", ur.Users.GetUserRole))
	r.Put("/users/{userID}/role", protectedRequest[dto.AssignRoleRequest](ur, "role:write", ur.Users.AssignUserRole))
	r.Delete("/users/{userID}/role", ur.protected("role:write", ur.Users.RemoveUserRole))
	r.Get("/users/{userID}/permissions", ur.protectedSelf("user:read", ur.Users.GetUserPermissions))
	r.Get("/users/{userID}/has-role", ur.protectedSelf("user:read", ur.Users.HasRole))
	r.Get("/users/{userID}/has-permission", ur.protectedSelf("user:read", ur.Users.HasPermission))
}
