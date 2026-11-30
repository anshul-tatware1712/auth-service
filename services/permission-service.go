package services

import (
	"auth-service/db/models"
	db "auth-service/db/repository"
	"auth-service/dto"
)

type PermissionService interface {
	CreatePermission(request dto.CreatePermissionRequest) (dto.PermissionResponse, error)
	GetPermissionByID(id int) (dto.PermissionResponse, error)
	GetPermissionByName(name string) (dto.PermissionResponse, error)
	ListPermissions() ([]dto.PermissionResponse, error)
	UpdatePermission(id int, request dto.UpdatePermissionRequest) (dto.PermissionResponse, error)
	DeletePermission(id int) error
	GetRolePermissions(roleID int) ([]dto.PermissionResponse, error)
	AssignPermissionToRole(roleID, permissionID int) error
	RemovePermissionFromRole(roleID, permissionID int) error
}

type PermissionServiceImpl struct {
	repository db.PermissionRepository
}

func NewPermissionService(repository db.PermissionRepository) PermissionService {
	return &PermissionServiceImpl{repository: repository}
}

func (s *PermissionServiceImpl) CreatePermission(request dto.CreatePermissionRequest) (dto.PermissionResponse, error) {
	permission := models.Permission{Name: request.Name, Desc: request.Desc, Resource: request.Resource, Action: request.Action}
	if err := s.repository.CreatePermission(permission); err != nil {
		return dto.PermissionResponse{}, err
	}
	return s.GetPermissionByName(request.Name)
}

func (s *PermissionServiceImpl) GetPermissionByID(id int) (dto.PermissionResponse, error) {
	permission, err := s.repository.GetPermissionById(id)
	return permissionResponse(permission), err
}

func (s *PermissionServiceImpl) GetPermissionByName(name string) (dto.PermissionResponse, error) {
	permission, err := s.repository.GetPermissionByName(name)
	return permissionResponse(permission), err
}

func (s *PermissionServiceImpl) ListPermissions() ([]dto.PermissionResponse, error) {
	permissions, err := s.repository.ListPermissions()
	if err != nil {
		return nil, err
	}
	return permissionResponses(permissions), nil
}

func (s *PermissionServiceImpl) UpdatePermission(id int, request dto.UpdatePermissionRequest) (dto.PermissionResponse, error) {
	if _, err := s.repository.GetPermissionById(id); err != nil {
		return dto.PermissionResponse{}, err
	}
	permission := models.Permission{Id: id, Name: request.Name, Desc: request.Desc, Resource: request.Resource, Action: request.Action}
	if err := s.repository.UpdatePermission(permission); err != nil {
		return dto.PermissionResponse{}, err
	}
	return s.GetPermissionByID(id)
}

func (s *PermissionServiceImpl) DeletePermission(id int) error {
	if _, err := s.repository.GetPermissionById(id); err != nil {
		return err
	}
	return s.repository.DeletePermission(id)
}

func (s *PermissionServiceImpl) GetRolePermissions(roleID int) ([]dto.PermissionResponse, error) {
	permissions, err := s.repository.GetRolePermissions(roleID)
	if err != nil {
		return nil, err
	}
	return permissionResponses(permissions), nil
}

func (s *PermissionServiceImpl) AssignPermissionToRole(roleID, permissionID int) error {
	return s.repository.AssignPermissionToRole(roleID, permissionID)
}

func (s *PermissionServiceImpl) RemovePermissionFromRole(roleID, permissionID int) error {
	return s.repository.RemovePermissionFromRole(roleID, permissionID)
}

func permissionResponse(permission models.Permission) dto.PermissionResponse {
	return dto.PermissionResponse{ID: permission.Id, Name: permission.Name, Desc: permission.Desc, Resource: permission.Resource, Action: permission.Action, CreatedAt: permission.CreatedAt, UpdatedAt: permission.UpdatedAt}
}

func permissionResponses(permissions []models.Permission) []dto.PermissionResponse {
	result := make([]dto.PermissionResponse, 0, len(permissions))
	for _, permission := range permissions {
		result = append(result, permissionResponse(permission))
	}
	return result
}
