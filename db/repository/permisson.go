package db

import (
	"auth-service/db/models"
	"database/sql"
)

type PermissionRepository interface {
	GetPermissionById(id int) (models.Permission, error)
	GetPermissionByName(name string) (models.Permission, error)
	ListPermissions() ([]models.Permission, error)
	CreatePermission(permission models.Permission) error
	UpdatePermission(permission models.Permission) error
	DeletePermission(id int) error
	GetRolePermissions(roleID int) ([]models.Permission, error)
	AssignPermissionToRole(roleID, permissionID int) error
	RemovePermissionFromRole(roleID, permissionID int) error
}

type PermissionRepositoryImpl struct {
	db *sql.DB
}

func NewPermissionRepository(db *sql.DB) PermissionRepository {
	return &PermissionRepositoryImpl{db: db}
}

func (r *PermissionRepositoryImpl) GetPermissionById(id int) (models.Permission, error) {
	return scanPermission(r.db.QueryRow("SELECT id, name, `desc`, resource, action, created_at, updated_at FROM permissions WHERE id = ?", id))
}

func (r *PermissionRepositoryImpl) GetPermissionByName(name string) (models.Permission, error) {
	return scanPermission(r.db.QueryRow("SELECT id, name, `desc`, resource, action, created_at, updated_at FROM permissions WHERE name = ?", name))
}

func (r *PermissionRepositoryImpl) ListPermissions() ([]models.Permission, error) {
	rows, err := r.db.Query("SELECT id, name, `desc`, resource, action, created_at, updated_at FROM permissions ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanPermissions(rows)
}

func (r *PermissionRepositoryImpl) CreatePermission(permission models.Permission) error {
	_, err := r.db.Exec("INSERT INTO permissions (name, `desc`, resource, action) VALUES (?, ?, ?, ?)", permission.Name, permission.Desc, permission.Resource, permission.Action)
	return err
}

func (r *PermissionRepositoryImpl) UpdatePermission(permission models.Permission) error {
	_, err := r.db.Exec("UPDATE permissions SET name = ?, `desc` = ?, resource = ?, action = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", permission.Name, permission.Desc, permission.Resource, permission.Action, permission.Id)
	return err
}

func (r *PermissionRepositoryImpl) DeletePermission(id int) error {
	_, err := r.db.Exec("DELETE FROM permissions WHERE id = ?", id)
	return err
}

func (r *PermissionRepositoryImpl) GetRolePermissions(roleID int) ([]models.Permission, error) {
	rows, err := r.db.Query("SELECT p.id, p.name, p.`desc`, p.resource, p.action, p.created_at, p.updated_at FROM permissions p JOIN role_permissions rp ON rp.permission_id = p.id WHERE rp.role_id = ? ORDER BY p.id", roleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanPermissions(rows)
}

func (r *PermissionRepositoryImpl) AssignPermissionToRole(roleID, permissionID int) error {
	_, err := r.db.Exec("INSERT INTO role_permissions (role_id, permission_id) VALUES (?, ?)", roleID, permissionID)
	return err
}

func (r *PermissionRepositoryImpl) RemovePermissionFromRole(roleID, permissionID int) error {
	_, err := r.db.Exec("DELETE FROM role_permissions WHERE role_id = ? AND permission_id = ?", roleID, permissionID)
	return err
}

func scanPermissions(rows *sql.Rows) ([]models.Permission, error) {
	permissions := []models.Permission{}
	for rows.Next() {
		permission, err := scanPermission(rows)
		if err != nil {
			return nil, err
		}
		permissions = append(permissions, permission)
	}
	return permissions, rows.Err()
}

func scanPermission(row rowScanner) (models.Permission, error) {
	var permission models.Permission
	var createdAt, updatedAt sql.NullString
	err := row.Scan(&permission.Id, &permission.Name, &permission.Desc, &permission.Resource, &permission.Action, &createdAt, &updatedAt)
	permission.CreatedAt = createdAt.String
	permission.UpdatedAt = updatedAt.String
	return permission, err
}
