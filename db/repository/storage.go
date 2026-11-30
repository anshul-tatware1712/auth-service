package db

import "database/sql"

//facilitates dependency injection for repos
type Storage struct {
	UserRepository       UserRepository
	RoleRepository       RoleRepository
	PermissionRepository PermissionRepository
}

func NewStorage(database *sql.DB) *Storage {
	return &Storage{
		UserRepository:       NewUserRepo(database),
		RoleRepository:       NewRoleRepository(database),
		PermissionRepository: NewPermissionRepository(database),
	}
}