package controller

import (
	"AuthService/dto"
	"AuthService/middleware"
	"AuthService/services"
	"AuthService/utils"
	"net/http"
)

type UserController struct {
	UserService services.UserService
}

func NewUserController(us services.UserService) *UserController {
	return &UserController{UserService: us}
}

func (uc *UserController) RegisterUser(w http.ResponseWriter, r *http.Request) error {
	req := middleware.ValidatedRegisterRequest(r)
	user, err := uc.UserService.CreateUser(req.Name, req.Email, req.Password)
	if err != nil {
		return err
	}
	return utils.WriteJsonToSuccessResponse(w, user)
}

func (uc *UserController) LoginUser(w http.ResponseWriter, r *http.Request) error {
	req := middleware.ValidatedAuthRequest(r)
	tokens, err := uc.UserService.LoginUser(req.Email, req.Password)
	if err != nil {
		return err
	}
	return utils.WriteJsonToSuccessResponse(w, tokens)
}

func (uc *UserController) RefreshToken(w http.ResponseWriter, r *http.Request) error {
	request, err := validatedRequest[dto.RefreshRequest](r)
	if err != nil {
		return err
	}
	tokens, err := uc.UserService.RefreshToken(request.RefreshToken)
	return respond(w, tokens, err)
}

func (uc *UserController) LogoutUser(w http.ResponseWriter, r *http.Request) error {
	request, err := validatedRequest[dto.RefreshRequest](r)
	if err != nil {
		return err
	}
	return respondEmpty(w, uc.UserService.LogoutUser(request.RefreshToken))
}

func (uc *UserController) CreateUser(w http.ResponseWriter, r *http.Request) error {
	request, err := validatedRequest[dto.CreateUserRequest](r)
	if err != nil {
		return err
	}
	user, err := uc.UserService.CreateUserRecord(*request)
	return respond(w, user, err)
}

func (uc *UserController) GetUserByID(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r, "userID")
	if err != nil {
		return err
	}
	user, err := uc.UserService.GetUserByID(id)
	return respond(w, user, err)
}

func (uc *UserController) GetUserByName(w http.ResponseWriter, r *http.Request) error {
	name, err := requestName(r)
	if err != nil {
		return err
	}
	user, err := uc.UserService.GetUserByName(name)
	return respond(w, user, err)
}

func (uc *UserController) GetUserByEmail(w http.ResponseWriter, r *http.Request) error {
	email := r.URL.Query().Get("email")
	if email == "" {
		return middleware.NewHTTPError(http.StatusBadRequest, "email is required")
	}
	user, err := uc.UserService.GetUserByEmail(email)
	return respond(w, user, err)
}

func (uc *UserController) ListUsers(w http.ResponseWriter, r *http.Request) error {
	users, err := uc.UserService.ListUsers()
	return respond(w, users, err)
}

func (uc *UserController) UpdateUser(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r, "userID")
	if err != nil {
		return err
	}
	request, err := validatedRequest[dto.UpdateUserRequest](r)
	if err != nil {
		return err
	}
	user, err := uc.UserService.UpdateUser(id, *request)
	return respond(w, user, err)
}

func (uc *UserController) DeleteUser(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r, "userID")
	if err != nil {
		return err
	}
	return respondEmpty(w, uc.UserService.DeleteUser(id))
}

func (uc *UserController) GetUserRole(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r, "userID")
	if err != nil {
		return err
	}
	role, err := uc.UserService.GetUserRole(id)
	return respond(w, role, err)
}

func (uc *UserController) AssignUserRole(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r, "userID")
	if err != nil {
		return err
	}
	request, err := validatedRequest[dto.AssignRoleRequest](r)
	if err != nil {
		return err
	}
	return respondEmpty(w, uc.UserService.AssignUserRole(id, request.RoleID))
}

func (uc *UserController) RemoveUserRole(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r, "userID")
	if err != nil {
		return err
	}
	return respondEmpty(w, uc.UserService.RemoveUserRole(id))
}

func (uc *UserController) GetUserPermissions(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r, "userID")
	if err != nil {
		return err
	}
	permissions, err := uc.UserService.GetUserPermissions(id)
	return respond(w, permissions, err)
}

func (uc *UserController) HasPermission(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r, "userID")
	if err != nil {
		return err
	}
	name, err := requestName(r)
	if err != nil {
		return err
	}
	hasPermission, err := uc.UserService.HasPermission(id, name)
	return respond(w, dto.HasPermissionResponse{HasPermission: hasPermission}, err)
}

func (uc *UserController) HasRole(w http.ResponseWriter, r *http.Request) error {
	id, err := requestID(r, "userID")
	if err != nil {
		return err
	}
	name, err := requestName(r)
	if err != nil {
		return err
	}
	hasRole, err := uc.UserService.HasRole(id, name)
	return respond(w, dto.HasRoleResponse{HasRole: hasRole}, err)
}
