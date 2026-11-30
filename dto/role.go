package dto

type CreateRoleRequest struct {
	Name string `json:"name" validate:"required,max=255"`
	Desc string `json:"desc" validate:"required,max=255"`
}

type UpdateRoleRequest struct {
	Name string `json:"name" validate:"required,max=255"`
	Desc string `json:"desc" validate:"required,max=255"`
}

type RoleResponse struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Desc      string `json:"desc"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type AssignRoleRequest struct {
	RoleID int `json:"role_id" validate:"required,gt=0"`
}

type HasRoleResponse struct {
	HasRole bool `json:"has_role"`
}
