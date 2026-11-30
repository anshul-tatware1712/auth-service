package models

type User struct {
	Id        int
	RoleId    *int
	Name      string
	Email     string
	Password  string
	CreatedAt string
	UpdatedAt string
}
