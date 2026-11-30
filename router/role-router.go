package router

import (
	"AuthService/controller"
	"AuthService/dto"
	"AuthService/middleware"

	"github.com/go-chi/chi/v5"
)

type RoleRouterConfig struct {
	Roles             *controller.RoleController
	Permissions       *controller.PermissionController
	PermissionChecker middleware.PermissionChecker
	JWTSecret         []byte
}

type RoleRouter struct {
	RoleRouterConfig
}

func NewRoleRouter(cfg RoleRouterConfig) Router {
	return &RoleRouter{RoleRouterConfig: cfg}
}

func (rr *RoleRouter) protected(permission string, handler middleware.HandlerFunc) middleware.HandlerFunc {
	handler = middleware.RequirePermission(rr.PermissionChecker, permission, handler)
	return middleware.AuthenticationMiddleware(rr.JWTSecret, handler)
}

func protectedRoleRequest[T any](rr *RoleRouter, permission string, handler middleware.HandlerFunc) middleware.HandlerFunc {
	return rr.protected(permission, middleware.RequestValidator[T](handler))
}

func (rr *RoleRouter) Register(r chi.Router) {
	r.Get("/roles", middleware.ErrorHandler(rr.protected("role:read", rr.Roles.ListRoles)))
	r.Post("/roles", middleware.ErrorHandler(protectedRoleRequest[dto.CreateRoleRequest](rr, "role:write", rr.Roles.CreateRole)))
	r.Get("/roles/by-name", middleware.ErrorHandler(rr.protected("role:read", rr.Roles.GetRoleByName)))
	r.Get("/roles/{roleID}", middleware.ErrorHandler(rr.protected("role:read", rr.Roles.GetRoleByID)))
	r.Put("/roles/{roleID}", middleware.ErrorHandler(protectedRoleRequest[dto.UpdateRoleRequest](rr, "role:write", rr.Roles.UpdateRole)))
	r.Delete("/roles/{roleID}", middleware.ErrorHandler(rr.protected("role:delete", rr.Roles.DeleteRole)))
	r.Get("/roles/{roleID}/permissions", middleware.ErrorHandler(rr.protected("permission:read", rr.Permissions.GetRolePermissions)))
	r.Post("/roles/{roleID}/permissions", middleware.ErrorHandler(protectedRoleRequest[dto.AssignPermissionRequest](rr, "permission:write", rr.Permissions.AssignPermissionToRole)))
	r.Delete("/roles/{roleID}/permissions/{permissionID}", middleware.ErrorHandler(rr.protected("permission:write", rr.Permissions.RemovePermissionFromRole)))
}
