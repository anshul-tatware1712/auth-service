package dto

type CreatePermissionRequest struct {
	Name     string `json:"name" validate:"required,max=255"`
	Desc     string `json:"desc" validate:"required,max=255"`
	Resource string `json:"resource" validate:"required,max=255"`
	Action   string `json:"action" validate:"required,max=255"`
}

type UpdatePermissionRequest struct {
	Name     string `json:"name" validate:"required,max=255"`
	Desc     string `json:"desc" validate:"required,max=255"`
	Resource string `json:"resource" validate:"required,max=255"`
	Action   string `json:"action" validate:"required,max=255"`
}

type PermissionResponse struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Desc      string `json:"desc"`
	Resource  string `json:"resource"`
	Action    string `json:"action"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type AssignPermissionRequest struct {
	PermissionID int `json:"permission_id" validate:"required,gt=0"`
}

type HasPermissionResponse struct {
	HasPermission bool `json:"has_permission"`
}
