package controller

import (
	"auth-service/dto"
	"auth-service/services"
	"net/http"
)

type RoleController struct {
	RoleService services.RoleService
}

func NewRoleController(service services.RoleService) *RoleController {
	return &RoleController{RoleService: service}
}

func (rc *RoleController) CreateRole(w http.ResponseWriter, r *http.Request) error {
	var request dto.CreateRoleRequest
	if err := readRequest(r, &request); err != nil {
		return err
	}
	role, err := rc.RoleService.CreateRole(request)
	return respond(w, role, err)
}

func (rc *RoleController) GetRoleByID(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r, "roleID")
	if err != nil {
		return err
	}
	role, err := rc.RoleService.GetRoleByID(id)
	return respond(w, role, err)
}

func (rc *RoleController) GetRoleByName(w http.ResponseWriter, r *http.Request) error {
	name, err := requestName(r)
	if err != nil {
		return err
	}
	role, err := rc.RoleService.GetRoleByName(name)
	return respond(w, role, err)
}

func (rc *RoleController) ListRoles(w http.ResponseWriter, r *http.Request) error {
	roles, err := rc.RoleService.ListRoles()
	return respond(w, roles, err)
}

func (rc *RoleController) UpdateRole(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r, "roleID")
	if err != nil {
		return err
	}
	var request dto.UpdateRoleRequest
	if err := readRequest(r, &request); err != nil {
		return err
	}
	role, err := rc.RoleService.UpdateRole(id, request)
	return respond(w, role, err)
}

func (rc *RoleController) DeleteRole(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r, "roleID")
	if err != nil {
		return err
	}
	return respondEmpty(w, rc.RoleService.DeleteRole(id))
}
