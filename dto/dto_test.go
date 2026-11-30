package dto

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/go-playground/validator/v10"
)

func TestRequestValidation(t *testing.T) {
	validate := validator.New()
	invalidID := -1
	tests := []struct {
		name    string
		request any
		valid   bool
	}{
		{"valid role", CreateRoleRequest{Name: "user", Desc: "standard user"}, true},
		{"missing role name", CreateRoleRequest{Desc: "standard user"}, false},
		{"role name too long", UpdateRoleRequest{Name: strings.Repeat("a", 256), Desc: "role"}, false},
		{"valid permission", CreatePermissionRequest{Name: "user:read", Desc: "read users", Resource: "user", Action: "read"}, true},
		{"missing permission action", UpdatePermissionRequest{Name: "user:read", Desc: "read users", Resource: "user"}, false},
		{"valid role assignment", AssignRoleRequest{RoleID: 1}, true},
		{"invalid role assignment", AssignRoleRequest{RoleID: -1}, false},
		{"valid permission assignment", AssignPermissionRequest{PermissionID: 1}, true},
		{"missing permission assignment", AssignPermissionRequest{}, false},
		{"valid user without role", CreateUserRequest{Email: "user@example.com", Password: "secret"}, true},
		{"invalid user role", CreateUserRequest{Email: "user@example.com", Password: "secret", RoleID: &invalidID}, false},
		{"invalid email", UpdateUserRequest{Email: "invalid", Password: "secret"}, false},
		{"short password", UpdateUserRequest{Email: "user@example.com", Password: "short"}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validate.Struct(test.request)
			if (err == nil) != test.valid {
				t.Fatalf("validation error = %v, want valid = %v", err, test.valid)
			}
		})
	}
}

func TestUserResponseJSON(t *testing.T) {
	encoded, err := json.Marshal(UserResponse{ID: 1, Email: "user@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	var response map[string]any
	if err := json.Unmarshal(encoded, &response); err != nil {
		t.Fatal(err)
	}
	if _, exists := response["password"]; exists {
		t.Fatal("user response contains password")
	}
	if roleID, exists := response["role_id"]; !exists || roleID != nil {
		t.Fatalf("role_id = %v, exists = %v; want null", roleID, exists)
	}
}
