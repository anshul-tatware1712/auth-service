package models

type RefreshToken struct {
	Id         int
	UserId     int
	TokenHash  string
	ExpiresAt  string
	RevokedAt  *string
	ReplacedBy *string
	CreatedAt  string
}
