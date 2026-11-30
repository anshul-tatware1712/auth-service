package db

import (
	"auth-service/db/models"
	"database/sql"
)

type RoleRepository interface {
	GetRoleById(id int) (models.Role, error)
	GetRoleByName(name string) (models.Role, error)
	ListRoles() ([]models.Role, error)
	CreateRole(role models.Role) error
	DeleteRole(id int) error
	UpdateRole(role models.Role) error
	HasPermission(roleName, permissionName string) (bool, error)
}

type RoleRepositoryImpl struct {
	db *sql.DB
}

func NewRoleRepository(db *sql.DB) RoleRepository {
	return &RoleRepositoryImpl{db: db}
}

func (r *RoleRepositoryImpl) GetRoleById(id int) (models.Role, error) {
	return scanRole(r.db.QueryRow("SELECT id, name, `desc`, created_at, updated_at FROM roles WHERE id = ?", id))
}

func (r *RoleRepositoryImpl) GetRoleByName(name string) (models.Role, error) {
	return scanRole(r.db.QueryRow("SELECT id, name, `desc`, created_at, updated_at FROM roles WHERE name = ?", name))
}

func (r *RoleRepositoryImpl) ListRoles() ([]models.Role, error) {
	rows, err := r.db.Query("SELECT id, name, `desc`, created_at, updated_at FROM roles ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	roles := []models.Role{}
	for rows.Next() {
		role, err := scanRole(rows)
		if err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}

func (r *RoleRepositoryImpl) CreateRole(role models.Role) error {
	_, err := r.db.Exec("INSERT INTO roles (name, `desc`) VALUES (?, ?)", role.Name, role.Desc)
	return err
}

func (r *RoleRepositoryImpl) UpdateRole(role models.Role) error {
	_, err := r.db.Exec("UPDATE roles SET name = ?, `desc` = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", role.Name, role.Desc, role.Id)
	return err
}

func (r *RoleRepositoryImpl) DeleteRole(id int) error {
	_, err := r.db.Exec("DELETE FROM roles WHERE id = ?", id)
	return err
}

func (r *RoleRepositoryImpl) HasPermission(roleName, permissionName string) (bool, error) {
	var exists bool
	err := r.db.QueryRow(
		"SELECT EXISTS (SELECT 1 FROM roles r JOIN role_permissions rp ON rp.role_id = r.id JOIN permissions p ON p.id = rp.permission_id WHERE r.name = ? AND p.name = ?)",
		roleName, permissionName,
	).Scan(&exists)
	return exists, err
}

func scanRole(row rowScanner) (models.Role, error) {
	var role models.Role
	var createdAt, updatedAt sql.NullString
	err := row.Scan(&role.Id, &role.Name, &role.Desc, &createdAt, &updatedAt)
	role.CreatedAt = createdAt.String
	role.UpdatedAt = updatedAt.String
	return role, err
}
