package services

import (
	"auth-service/db/models"
	db "auth-service/db/repository"
	"auth-service/utils"
	"fmt"
)

type UserService interface {
	CreateUser(email, password string) *models.User
	LoginUser(email, password string) (string, error)
}
type UserService1 struct {
	UserRepository db.UserRepository
	JWTSecret      []byte
}

func NewUserService(_userRepo db.UserRepository, jwtSecret []byte) UserService {
	return &UserService1{UserRepository: _userRepo, JWTSecret: jwtSecret}
}

func (s *UserService1) CreateUser(email string, password string) *models.User {
	hashed, _ := utils.HashPassword(password)
	u := s.UserRepository.CreateUser(email, hashed)
	return u
}
func (s *UserService1) LoginUser(email string, password string) (string, error) {
	u, err := s.UserRepository.GetUserByEmail(email)
	if err != nil {
		fmt.Println("user not found")
		return "", fmt.Errorf("User not found")
	}
	if !utils.CheckPassword(u.Password, password) {
		return "", fmt.Errorf("Wrong password")
	}

	tokenString, err := utils.SignAccessToken(u.Id, s.JWTSecret)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}
