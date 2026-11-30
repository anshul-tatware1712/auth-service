package router

import (
	"AuthService/controller"
	"AuthService/dto"
	"AuthService/middleware"

	"github.com/go-chi/chi/v5"
)

type PermissionRouterConfig struct {
	Permissions       *controller.PermissionController
	PermissionChecker middleware.PermissionChecker
	JWTSecret         []byte
}

type PermissionRouter struct {
	PermissionRouterConfig
}

func NewPermissionRouter(cfg PermissionRouterConfig) Router {
	return &PermissionRouter{PermissionRouterConfig: cfg}
}

func (pr *PermissionRouter) protected(permission string, handler middleware.HandlerFunc) middleware.HandlerFunc {
	handler = middleware.RequirePermission(pr.PermissionChecker, permission, handler)
	return middleware.AuthenticationMiddleware(pr.JWTSecret, handler)
}

func (pr *PermissionRouter) Register(r chi.Router) {
	r.Get("/permissions", middleware.ErrorHandler(pr.protected("permission:read", pr.Permissions.ListPermissions)))
	r.Post("/permissions", middleware.ErrorHandler(pr.protected("permission:write", middleware.RequestValidator[dto.CreatePermissionRequest](pr.Permissions.CreatePermission))))
	r.Get("/permissions/by-name", middleware.ErrorHandler(pr.protected("permission:read", pr.Permissions.GetPermissionByName)))
	r.Get("/permissions/{permissionID}", middleware.ErrorHandler(pr.protected("permission:read", pr.Permissions.GetPermissionByID)))
	r.Put("/permissions/{permissionID}", middleware.ErrorHandler(pr.protected("permission:write", middleware.RequestValidator[dto.UpdatePermissionRequest](pr.Permissions.UpdatePermission))))
	r.Delete("/permissions/{permissionID}", middleware.ErrorHandler(pr.protected("permission:delete", pr.Permissions.DeletePermission)))
}
