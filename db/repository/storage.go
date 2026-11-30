package db

import "database/sql"

// facilitates dependency injection for repos
type Storage struct {
	UserRepository         UserRepository
	RoleRepository         RoleRepository
	PermissionRepository   PermissionRepository
	RefreshTokenRepository RefreshTokenRepository
}

func NewStorage(database *sql.DB) *Storage {
	return &Storage{
		UserRepository:         NewUserRepo(database),
		RoleRepository:         NewRoleRepository(database),
		PermissionRepository:   NewPermissionRepository(database),
		RefreshTokenRepository: NewRefreshTokenRepo(database),
	}
}
