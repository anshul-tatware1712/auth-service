package services

import (
	"auth-service/db/models"
	db "auth-service/db/repository"
	"auth-service/dto"
	"auth-service/middleware"
	"auth-service/utils"
	"database/sql"
	"errors"
)

type UserService interface {
	CreateUser(email, password string) (dto.UserResponse, error)
	LoginUser(email, password string) (string, error)
	CreateUserRecord(request dto.CreateUserRequest) (dto.UserResponse, error)
	GetUserByID(id int) (dto.UserResponse, error)
	GetUserByName(name string) (dto.UserResponse, error)
	GetUserByEmail(email string) (dto.UserResponse, error)
	ListUsers() ([]dto.UserResponse, error)
	UpdateUser(id int, request dto.UpdateUserRequest) (dto.UserResponse, error)
	DeleteUser(id int) error
	GetUserRole(id int) (dto.RoleResponse, error)
	AssignUserRole(userID, roleID int) error
	RemoveUserRole(userID int) error
	GetUserPermissions(id int) ([]dto.PermissionResponse, error)
	HasPermission(id int, name string) (bool, error)
	HasRole(id int, name string) (bool, error)
}
type UserService1 struct {
	UserRepository db.UserRepository
	JWTSecret      []byte
}

func NewUserService(_userRepo db.UserRepository, jwtSecret []byte) UserService {
	return &UserService1{UserRepository: _userRepo, JWTSecret: jwtSecret}
}

func (s *UserService1) CreateUser(email string, password string) (dto.UserResponse, error) {
	return s.CreateUserRecord(dto.CreateUserRequest{Email: email, Password: password})
}

func (s *UserService1) CreateUserRecord(request dto.CreateUserRequest) (dto.UserResponse, error) {
	hashed, err := utils.HashPassword(request.Password)
	if err != nil {
		return dto.UserResponse{}, err
	}
	id, err := s.UserRepository.CreateUserRecord(models.User{Name: request.Name, Email: request.Email, Password: hashed, RoleId: request.RoleID})
	if err != nil {
		return dto.UserResponse{}, err
	}
	user, err := s.UserRepository.GetUserById(int(id))
	if err != nil {
		return dto.UserResponse{}, err
	}
	return userResponse(user), nil
}

func (s *UserService1) GetUserByID(id int) (dto.UserResponse, error) {
	user, err := s.UserRepository.GetUserById(id)
	return userResponse(user), err
}

func (s *UserService1) GetUserByName(name string) (dto.UserResponse, error) {
	user, err := s.UserRepository.GetUserByName(name)
	return userResponse(user), err
}

func (s *UserService1) GetUserByEmail(email string) (dto.UserResponse, error) {
	user, err := s.UserRepository.GetUserByEmail(email)
	return userResponse(user), err
}

func (s *UserService1) ListUsers() ([]dto.UserResponse, error) {
	users, err := s.UserRepository.ListUsers()
	if err != nil {
		return nil, err
	}
	result := make([]dto.UserResponse, 0, len(users))
	for _, user := range users {
		result = append(result, userResponse(user))
	}
	return result, nil
}

func (s *UserService1) UpdateUser(id int, request dto.UpdateUserRequest) (dto.UserResponse, error) {
	user, err := s.UserRepository.GetUserById(id)
	if err != nil {
		return dto.UserResponse{}, err
	}
	hashed, err := utils.HashPassword(request.Password)
	if err != nil {
		return dto.UserResponse{}, err
	}
	user.Name, user.Email, user.Password = request.Name, request.Email, hashed
	if err := s.UserRepository.UpdateUser(user); err != nil {
		return dto.UserResponse{}, err
	}
	return s.GetUserByID(id)
}

func (s *UserService1) DeleteUser(id int) error {
	if _, err := s.UserRepository.GetUserById(id); err != nil {
		return err
	}
	return s.UserRepository.DeleteUser(id)
}

func (s *UserService1) GetUserRole(id int) (dto.RoleResponse, error) {
	role, err := s.UserRepository.GetUserRole(id)
	return roleResponse(role), err
}

func (s *UserService1) AssignUserRole(userID, roleID int) error {
	if _, err := s.UserRepository.GetUserById(userID); err != nil {
		return err
	}
	return s.UserRepository.AssignUserRole(userID, roleID)
}

func (s *UserService1) RemoveUserRole(userID int) error {
	if _, err := s.UserRepository.GetUserById(userID); err != nil {
		return err
	}
	return s.UserRepository.RemoveUserRole(userID)
}

func (s *UserService1) GetUserPermissions(id int) ([]dto.PermissionResponse, error) {
	if _, err := s.UserRepository.GetUserById(id); err != nil {
		return nil, err
	}
	permissions, err := s.UserRepository.GetUserPermissions(id)
	if err != nil {
		return nil, err
	}
	return permissionResponses(permissions), nil
}

func (s *UserService1) HasPermission(id int, name string) (bool, error) {
	return s.UserRepository.HasPermission(id, name)
}

func (s *UserService1) HasRole(id int, name string) (bool, error) {
	return s.UserRepository.HasRole(id, name)
}
func (s *UserService1) LoginUser(email string, password string) (string, error) {
	u, err := s.UserRepository.GetUserByEmail(email)
	if errors.Is(err, sql.ErrNoRows) {
		return "", middleware.ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}
	if !utils.CheckPassword(u.Password, password) {
		return "", middleware.ErrInvalidCredentials
	}

	role, err := s.UserRepository.GetUserRole(u.Id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}

	tokenString, err := utils.SignAccessToken(u.Id, role.Name, s.JWTSecret)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func userResponse(user models.User) dto.UserResponse {
	return dto.UserResponse{
		ID: user.Id, Name: user.Name, Email: user.Email, RoleID: user.RoleId,
		CreatedAt: user.CreatedAt, UpdatedAt: user.UpdatedAt,
	}
}
