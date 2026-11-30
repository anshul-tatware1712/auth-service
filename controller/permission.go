package controller

import (
	"auth-service/dto"
	"auth-service/services"
	"net/http"
)

type PermissionController struct {
	PermissionService services.PermissionService
}

func NewPermissionController(service services.PermissionService) *PermissionController {
	return &PermissionController{PermissionService: service}
}

func (pc *PermissionController) CreatePermission(w http.ResponseWriter, r *http.Request) error {
	var request dto.CreatePermissionRequest
	if err := readRequest(r, &request); err != nil {
		return err
	}
	permission, err := pc.PermissionService.CreatePermission(request)
	return respond(w, permission, err)
}

func (pc *PermissionController) GetPermissionByID(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r, "permissionID")
	if err != nil {
		return err
	}
	permission, err := pc.PermissionService.GetPermissionByID(id)
	return respond(w, permission, err)
}

func (pc *PermissionController) GetPermissionByName(w http.ResponseWriter, r *http.Request) error {
	name, err := requestName(r)
	if err != nil {
		return err
	}
	permission, err := pc.PermissionService.GetPermissionByName(name)
	return respond(w, permission, err)
}

func (pc *PermissionController) ListPermissions(w http.ResponseWriter, r *http.Request) error {
	permissions, err := pc.PermissionService.ListPermissions()
	return respond(w, permissions, err)
}

func (pc *PermissionController) UpdatePermission(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r, "permissionID")
	if err != nil {
		return err
	}
	var request dto.UpdatePermissionRequest
	if err := readRequest(r, &request); err != nil {
		return err
	}
	permission, err := pc.PermissionService.UpdatePermission(id, request)
	return respond(w, permission, err)
}

func (pc *PermissionController) DeletePermission(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r, "permissionID")
	if err != nil {
		return err
	}
	return respondEmpty(w, pc.PermissionService.DeletePermission(id))
}

func (pc *PermissionController) GetRolePermissions(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r, "roleID")
	if err != nil {
		return err
	}
	permissions, err := pc.PermissionService.GetRolePermissions(id)
	return respond(w, permissions, err)
}

func (pc *PermissionController) AssignPermissionToRole(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r, "roleID")
	if err != nil {
		return err
	}
	var request dto.AssignPermissionRequest
	if err := readRequest(r, &request); err != nil {
		return err
	}
	return respondEmpty(w, pc.PermissionService.AssignPermissionToRole(id, request.PermissionID))
}

func (pc *PermissionController) RemovePermissionFromRole(w http.ResponseWriter, r *http.Request) error {
	roleID, err := requestID(r, "roleID")
	if err != nil {
		return err
	}
	permissionID, err := requestID(r, "permissionID")
	if err != nil {
		return err
	}
	return respondEmpty(w, pc.PermissionService.RemovePermissionFromRole(roleID, permissionID))
}
