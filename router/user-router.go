package router

import (
	"auth-service/controller"
	"auth-service/dto"
	"auth-service/middleware"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type UserRouterConfig struct {
	Users               *controller.UserController
	Roles               *controller.RoleController
	Permissions         *controller.PermissionController
	OAuth               *controller.OAuthController
	PermissionChecker   middleware.PermissionChecker
	JWTSecret           []byte
	ProxyBaseURL        string
	HotelProxyBaseURL   string
	BookingProxyBaseURL string
}

type UserRouter struct {
	UserRouterConfig
}

func NewUserRouter(cfg UserRouterConfig) Router {
	return &UserRouter{UserRouterConfig: cfg}
}

func (ur *UserRouter) public(handler middleware.HandlerFunc) http.HandlerFunc {
	return middleware.ErrorHandler(handler)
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
	r.Post("/signup", ur.public(middleware.RegisterRequestValidator(ur.Users.RegisterUser)))
	r.Post("/login", ur.public(middleware.AuthRequestValidator(ur.Users.LoginUser)))
	r.Post("/refresh-token", ur.public(middleware.RequestValidator[dto.RefreshRequest](ur.Users.RefreshToken)))
	r.Get("/auth/google/login", ur.public(ur.OAuth.GoogleLogin))
	r.Get("/auth/google/callback", ur.public(ur.OAuth.GoogleCallback))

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

	r.Get("/roles", ur.protected("role:read", ur.Roles.ListRoles))
	r.Post("/roles", protectedRequest[dto.CreateRoleRequest](ur, "role:write", ur.Roles.CreateRole))
	r.Get("/roles/by-name", ur.protected("role:read", ur.Roles.GetRoleByName))
	r.Get("/roles/{roleID}", ur.protected("role:read", ur.Roles.GetRoleByID))
	r.Put("/roles/{roleID}", protectedRequest[dto.UpdateRoleRequest](ur, "role:write", ur.Roles.UpdateRole))
	r.Delete("/roles/{roleID}", ur.protected("role:delete", ur.Roles.DeleteRole))
	r.Get("/roles/{roleID}/permissions", ur.protected("permission:read", ur.Permissions.GetRolePermissions))
	r.Post("/roles/{roleID}/permissions", protectedRequest[dto.AssignPermissionRequest](ur, "permission:write", ur.Permissions.AssignPermissionToRole))
	r.Delete("/roles/{roleID}/permissions/{permissionID}", ur.protected("permission:write", ur.Permissions.RemovePermissionFromRole))

	r.Get("/permissions", ur.protected("permission:read", ur.Permissions.ListPermissions))
	r.Post("/permissions", protectedRequest[dto.CreatePermissionRequest](ur, "permission:write", ur.Permissions.CreatePermission))
	r.Get("/permissions/by-name", ur.protected("permission:read", ur.Permissions.GetPermissionByName))
	r.Get("/permissions/{permissionID}", ur.protected("permission:read", ur.Permissions.GetPermissionByID))
	r.Put("/permissions/{permissionID}", protectedRequest[dto.UpdatePermissionRequest](ur, "permission:write", ur.Permissions.UpdatePermission))
	r.Delete("/permissions/{permissionID}", ur.protected("permission:delete", ur.Permissions.DeletePermission))

	proxy := middleware.ProxyMiddleware(ur.ProxyBaseURL, "/user", nil)
	proxyHandler := middleware.ErrorHandler(middleware.AuthenticationMiddleware(ur.JWTSecret, proxy))
	r.Handle("/user", proxyHandler)
	r.Handle("/user/*", proxyHandler)

	hotelProxy := middleware.ProxyMiddleware(ur.HotelProxyBaseURL, "/hotel", nil)
	hotelProxyHandler := middleware.ErrorHandler(middleware.AuthenticationMiddleware(ur.JWTSecret, hotelProxy))
	r.Handle("/hotel", hotelProxyHandler)
	r.Handle("/hotel/*", hotelProxyHandler)

	bookingProxy := middleware.ProxyMiddleware(ur.BookingProxyBaseURL, "/booking", nil)
	bookingProxyHandler := middleware.ErrorHandler(middleware.AuthenticationMiddleware(ur.JWTSecret, bookingProxy))
	r.Handle("/booking", bookingProxyHandler)
	r.Handle("/booking/*", bookingProxyHandler)
}
