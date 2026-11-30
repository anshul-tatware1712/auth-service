package db

import (
	"auth-service/db/models"
	"database/sql"
	"fmt"
)

type UserRepository interface {
	CreateUser(email, hashedPassword string) *models.User
	CreateUserRecord(user models.User) (int64, error)
	GetUserById(id int) (models.User, error)
	GetUserByName(name string) (models.User, error)
	GetUserByEmail(email string) (models.User, error)
	ListUsers() ([]models.User, error)
	UpdateUser(user models.User) error
	DeleteUser(id int) error
	GetUserRole(userID int) (models.Role, error)
	AssignUserRole(userID, roleID int) error
	RemoveUserRole(userID int) error
	GetUserPermissions(userID int) ([]models.Permission, error)
	HasPermission(userID int, permissionName string) (bool, error)
	HasRole(userID int, roleName string) (bool, error)
}

type UserRepo1 struct {
	db *sql.DB
}

func NewUserRepo(_db *sql.DB) UserRepository {
	return &UserRepo1{db: _db}
}

func (r *UserRepo1) CreateUser(email, hashedPassword string) *models.User {
	query := "INSERT INTO users (email, password) VALUES (?, ?)"
	_, err := r.db.Exec(query, email, hashedPassword)
	if err != nil {
		fmt.Println(err)
	}
	return &models.User{Email: email}
}

func (r *UserRepo1) CreateUserRecord(user models.User) (int64, error) {
	result, err := r.db.Exec("INSERT INTO users (name, email, password, role_id) VALUES (?, ?, ?, ?)", user.Name, user.Email, user.Password, user.RoleId)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *UserRepo1) GetUserById(id int) (models.User, error) {
	return scanUser(r.db.QueryRow("SELECT id, name, email, password, role_id, created_at, updated_at FROM users WHERE id = ?", id))
}

func (r *UserRepo1) GetUserByName(name string) (models.User, error) {
	return scanUser(r.db.QueryRow("SELECT id, name, email, password, role_id, created_at, updated_at FROM users WHERE name = ? ORDER BY id LIMIT 1", name))
}

func (r *UserRepo1) GetUserByEmail(email string) (models.User, error) {
	return scanUser(r.db.QueryRow("SELECT id, name, email, password, role_id, created_at, updated_at FROM users WHERE email = ? ORDER BY id LIMIT 1", email))
}

func (r *UserRepo1) ListUsers() ([]models.User, error) {
	rows, err := r.db.Query("SELECT id, name, email, password, role_id, created_at, updated_at FROM users ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (r *UserRepo1) UpdateUser(user models.User) error {
	_, err := r.db.Exec("UPDATE users SET name = ?, email = ?, password = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", user.Name, user.Email, user.Password, user.Id)
	return err
}

func (r *UserRepo1) DeleteUser(id int) error {
	_, err := r.db.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}

func (r *UserRepo1) GetUserRole(userID int) (models.Role, error) {
	return scanRole(r.db.QueryRow("SELECT r.id, r.name, r.`desc`, r.created_at, r.updated_at FROM roles r JOIN users u ON u.role_id = r.id WHERE u.id = ?", userID))
}

func (r *UserRepo1) AssignUserRole(userID, roleID int) error {
	_, err := r.db.Exec("UPDATE users SET role_id = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?", roleID, userID)
	return err
}

func (r *UserRepo1) RemoveUserRole(userID int) error {
	_, err := r.db.Exec("UPDATE users SET role_id = NULL, updated_at = CURRENT_TIMESTAMP WHERE id = ?", userID)
	return err
}

func (r *UserRepo1) GetUserPermissions(userID int) ([]models.Permission, error) {
	rows, err := r.db.Query("SELECT p.id, p.name, p.`desc`, p.resource, p.action, p.created_at, p.updated_at FROM permissions p JOIN role_permissions rp ON rp.permission_id = p.id JOIN users u ON u.role_id = rp.role_id WHERE u.id = ? ORDER BY p.id", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanPermissions(rows)
}

func (r *UserRepo1) HasPermission(userID int, permissionName string) (bool, error) {
	var exists bool
	err := r.db.QueryRow("SELECT EXISTS (SELECT 1 FROM users u JOIN role_permissions rp ON rp.role_id = u.role_id JOIN permissions p ON p.id = rp.permission_id WHERE u.id = ? AND p.name = ?)", userID, permissionName).Scan(&exists)
	return exists, err
}

func (r *UserRepo1) HasRole(userID int, roleName string) (bool, error) {
	var exists bool
	err := r.db.QueryRow("SELECT EXISTS (SELECT 1 FROM users u JOIN roles r ON r.id = u.role_id WHERE u.id = ? AND r.name = ?)", userID, roleName).Scan(&exists)
	return exists, err
}

type rowScanner interface {
	Scan(...any) error
}

func scanUser(row rowScanner) (models.User, error) {
	var user models.User
	var name, email, password, createdAt, updatedAt sql.NullString
	err := row.Scan(&user.Id, &name, &email, &password, &user.RoleId, &createdAt, &updatedAt)
	user.Name = name.String
	user.Email = email.String
	user.Password = password.String
	user.CreatedAt = createdAt.String
	user.UpdatedAt = updatedAt.String
	return user, err
}
