package services

import (
	"AuthService/db/models"
	db "AuthService/db/repository"
	"AuthService/dto"
	"AuthService/middleware"
	"AuthService/utils"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

type UserService interface {
	CreateUser(name, email, password string) (dto.UserResponse, error)
	LoginUser(email, password string) (dto.TokenResponse, error)
	LoginWithGoogle(email, name string) (dto.TokenResponse, error)
	RefreshToken(refreshToken string) (dto.TokenResponse, error)
	LogoutUser(refreshToken string) error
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
	UserRepository         db.UserRepository
	RefreshTokenRepository db.RefreshTokenRepository
	RoleRepository         db.RoleRepository
	JWTSecret              []byte
	AccessTokenTTL         time.Duration
	RefreshTokenTTL        time.Duration
}

const defaultSignupRole = "user"

func NewUserService(_userRepo db.UserRepository, _refreshTokenRepo db.RefreshTokenRepository, _roleRepo db.RoleRepository, jwtSecret []byte, accessTokenTTL, refreshTokenTTL time.Duration) UserService {
	return &UserService1{UserRepository: _userRepo, RefreshTokenRepository: _refreshTokenRepo, RoleRepository: _roleRepo, JWTSecret: jwtSecret, AccessTokenTTL: accessTokenTTL, RefreshTokenTTL: refreshTokenTTL}
}

func (s *UserService1) CreateUser(name string, email string, password string) (dto.UserResponse, error) {
	return s.CreateUserRecord(dto.CreateUserRequest{Name: name, Email: email, Password: password})
}

func (s *UserService1) CreateUserRecord(request dto.CreateUserRequest) (dto.UserResponse, error) {
	if _, err := s.UserRepository.GetUserByEmail(request.Email); err == nil {
		return dto.UserResponse{}, middleware.NewBadRequest("Email already registered")
	} else if !errors.Is(err, sql.ErrNoRows) {
		return dto.UserResponse{}, err
	}

	hashed, err := utils.HashPassword(request.Password)
	if err != nil {
		return dto.UserResponse{}, err
	}
	roleID := request.RoleID
	if roleID == nil {
		if defaultRole, roleErr := s.RoleRepository.GetRoleByName(defaultSignupRole); roleErr == nil {
			id := defaultRole.Id
			roleID = &id
		}
	}
	id, err := s.UserRepository.CreateUserRecord(models.User{Name: request.Name, Email: request.Email, Password: hashed, RoleId: roleID})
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
func (s *UserService1) LoginUser(email string, password string) (dto.TokenResponse, error) {
	u, err := s.UserRepository.GetUserByEmail(email)
	if errors.Is(err, sql.ErrNoRows) {
		return dto.TokenResponse{}, middleware.NewBadRequest("Email not found")
	}
	if err != nil {
		return dto.TokenResponse{}, err
	}
	if !utils.CheckPassword(u.Password, password) {
		return dto.TokenResponse{}, middleware.NewBadRequest("Invalid password")
	}

	role, err := s.UserRepository.GetUserRole(u.Id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return dto.TokenResponse{}, err
	}

	return s.issueTokens(u.Id, role.Name)
}

func (s *UserService1) LoginWithGoogle(email, name string) (dto.TokenResponse, error) {
	u, err := s.UserRepository.GetUserByEmail(email)
	if errors.Is(err, sql.ErrNoRows) {
		u, err = s.createOAuthUser(email, name)
	}
	if err != nil {
		return dto.TokenResponse{}, err
	}

	role, err := s.UserRepository.GetUserRole(u.Id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return dto.TokenResponse{}, err
	}
	return s.issueTokens(u.Id, role.Name)
}

func (s *UserService1) createOAuthUser(email, name string) (models.User, error) {
	randomPassword := make([]byte, 32)
	if _, err := rand.Read(randomPassword); err != nil {
		return models.User{}, err
	}
	hashed, err := utils.HashPassword(hex.EncodeToString(randomPassword))
	if err != nil {
		return models.User{}, err
	}
	var roleID *int
	if defaultRole, roleErr := s.RoleRepository.GetRoleByName(defaultSignupRole); roleErr == nil {
		id := defaultRole.Id
		roleID = &id
	}
	id, err := s.UserRepository.CreateUserRecord(models.User{Name: name, Email: email, Password: hashed, RoleId: roleID})
	if err != nil {
		return models.User{}, err
	}
	return s.UserRepository.GetUserById(int(id))
}

func (s *UserService1) RefreshToken(refreshToken string) (dto.TokenResponse, error) {
	hash := utils.HashRefreshToken(refreshToken)
	stored, err := s.RefreshTokenRepository.GetByHash(hash)
	if errors.Is(err, sql.ErrNoRows) {
		return dto.TokenResponse{}, middleware.NewBadRequest("Invalid token")
	}
	if err != nil {
		return dto.TokenResponse{}, err
	}
	if stored.RevokedAt != nil {
		_ = s.RefreshTokenRepository.RevokeAllForUser(stored.UserId)
		return dto.TokenResponse{}, middleware.NewBadRequest("Token revoked")
	}
	expiresAt, err := time.Parse("2006-01-02 15:04:05", stored.ExpiresAt)
	if err != nil || time.Now().After(expiresAt) {
		return dto.TokenResponse{}, middleware.NewBadRequest("Token expired")
	}

	role, err := s.UserRepository.GetUserRole(stored.UserId)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return dto.TokenResponse{}, err
	}
	tokens, newHash, err := s.buildTokens(stored.UserId, role.Name)
	if err != nil {
		return dto.TokenResponse{}, err
	}
	if err := s.RefreshTokenRepository.Revoke(hash, newHash); err != nil {
		return dto.TokenResponse{}, err
	}
	return tokens, nil
}

func (s *UserService1) LogoutUser(refreshToken string) error {
	return s.RefreshTokenRepository.Revoke(utils.HashRefreshToken(refreshToken), "")
}

func (s *UserService1) issueTokens(userID int, role string) (dto.TokenResponse, error) {
	tokens, _, err := s.buildTokens(userID, role)
	return tokens, err
}

func (s *UserService1) buildTokens(userID int, role string) (dto.TokenResponse, string, error) {
	accessToken, accessExpiresAt, err := utils.SignAccessToken(userID, role, s.JWTSecret, s.AccessTokenTTL)
	if err != nil {
		return dto.TokenResponse{}, "", err
	}
	refreshToken, refreshHash, err := utils.GenerateRefreshToken()
	if err != nil {
		return dto.TokenResponse{}, "", err
	}
	refreshExpiresAt := time.Now().Add(s.RefreshTokenTTL)
	if err := s.RefreshTokenRepository.Create(userID, refreshHash, refreshExpiresAt); err != nil {
		return dto.TokenResponse{}, "", err
	}
	return dto.TokenResponse{
		AccessToken:           accessToken,
		AccessTokenExpiresAt:  accessExpiresAt.Format(time.RFC3339),
		RefreshToken:          refreshToken,
		RefreshTokenExpiresAt: refreshExpiresAt.Format(time.RFC3339),
	}, refreshHash, nil
}

func userResponse(user models.User) dto.UserResponse {
	return dto.UserResponse{
		ID: user.Id, Name: user.Name, Email: user.Email, RoleID: user.RoleId,
		CreatedAt: user.CreatedAt, UpdatedAt: user.UpdatedAt,
	}
}
