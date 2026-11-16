package controller

import (
	"auth-service/middleware"
	"auth-service/services"
	"auth-service/utils"
	"net/http"
)

type UserController struct {
	UserService services.UserService
}

func NewUserController(us services.UserService) *UserController {
	return &UserController{UserService: us}
}

func (uc *UserController) RegisterUser(w http.ResponseWriter, r *http.Request) error {
	req := middleware.ValidatedAuthRequest(r)
	user := uc.UserService.CreateUser(req.Email, req.Password)
	return utils.WriteJsonToSuccessResponse(w, user)
}

func (uc *UserController) LoginUser(w http.ResponseWriter, r *http.Request) error {
	req := middleware.ValidatedAuthRequest(r)
	accessToken, err := uc.UserService.LoginUser(req.Email, req.Password)
	if err != nil {
		return middleware.NewHTTPError(http.StatusUnauthorized, err.Error())
	}
	return utils.WriteJsonToSuccessResponse(w, accessToken)
}
