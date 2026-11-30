package services

import (
	"auth-service/db/models"
	db "auth-service/db/repository"
	"auth-service/dto"
)

type RoleService interface {
	CreateRole(request dto.CreateRoleRequest) (dto.RoleResponse, error)
	GetRoleByID(id int) (dto.RoleResponse, error)
	GetRoleByName(name string) (dto.RoleResponse, error)
	ListRoles() ([]dto.RoleResponse, error)
	UpdateRole(id int, request dto.UpdateRoleRequest) (dto.RoleResponse, error)
	DeleteRole(id int) error
	HasPermission(roleName, permissionName string) (bool, error)
}

type RoleServiceImpl struct {
	repository db.RoleRepository
}

func NewRoleService(repository db.RoleRepository) RoleService {
	return &RoleServiceImpl{repository: repository}
}

func (s *RoleServiceImpl) CreateRole(request dto.CreateRoleRequest) (dto.RoleResponse, error) {
	if err := s.repository.CreateRole(models.Role{Name: request.Name, Desc: request.Desc}); err != nil {
		return dto.RoleResponse{}, err
	}
	return s.GetRoleByName(request.Name)
}

func (s *RoleServiceImpl) GetRoleByID(id int) (dto.RoleResponse, error) {
	role, err := s.repository.GetRoleById(id)
	return roleResponse(role), err
}

func (s *RoleServiceImpl) GetRoleByName(name string) (dto.RoleResponse, error) {
	role, err := s.repository.GetRoleByName(name)
	return roleResponse(role), err
}

func (s *RoleServiceImpl) ListRoles() ([]dto.RoleResponse, error) {
	roles, err := s.repository.ListRoles()
	if err != nil {
		return nil, err
	}
	result := make([]dto.RoleResponse, 0, len(roles))
	for _, role := range roles {
		result = append(result, roleResponse(role))
	}
	return result, nil
}

func (s *RoleServiceImpl) UpdateRole(id int, request dto.UpdateRoleRequest) (dto.RoleResponse, error) {
	if _, err := s.repository.GetRoleById(id); err != nil {
		return dto.RoleResponse{}, err
	}
	if err := s.repository.UpdateRole(models.Role{Id: id, Name: request.Name, Desc: request.Desc}); err != nil {
		return dto.RoleResponse{}, err
	}
	return s.GetRoleByID(id)
}

func (s *RoleServiceImpl) DeleteRole(id int) error {
	if _, err := s.repository.GetRoleById(id); err != nil {
		return err
	}
	return s.repository.DeleteRole(id)
}

func (s *RoleServiceImpl) HasPermission(roleName, permissionName string) (bool, error) {
	if roleName == "" {
		return false, nil
	}
	return s.repository.HasPermission(roleName, permissionName)
}

func roleResponse(role models.Role) dto.RoleResponse {
	return dto.RoleResponse{ID: role.Id, Name: role.Name, Desc: role.Desc, CreatedAt: role.CreatedAt, UpdatedAt: role.UpdatedAt}
}
