package db

import (
	"auth-service/db/models"
	"database/sql"
	"time"
)

type RefreshTokenRepository interface {
	Create(userID int, tokenHash string, expiresAt time.Time) error
	GetByHash(tokenHash string) (models.RefreshToken, error)
	Revoke(tokenHash, replacedByHash string) error
	RevokeAllForUser(userID int) error
}

type RefreshTokenRepo1 struct {
	db *sql.DB
}

func NewRefreshTokenRepo(_db *sql.DB) RefreshTokenRepository {
	return &RefreshTokenRepo1{db: _db}
}

func (r *RefreshTokenRepo1) Create(userID int, tokenHash string, expiresAt time.Time) error {
	_, err := r.db.Exec("INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES (?, ?, ?)", userID, tokenHash, expiresAt)
	return err
}

func (r *RefreshTokenRepo1) GetByHash(tokenHash string) (models.RefreshToken, error) {
	var t models.RefreshToken
	var expiresAt, createdAt sql.NullString
	var revokedAt, replacedBy sql.NullString
	err := r.db.QueryRow(
		"SELECT id, user_id, token_hash, expires_at, revoked_at, replaced_by, created_at FROM refresh_tokens WHERE token_hash = ?",
		tokenHash,
	).Scan(&t.Id, &t.UserId, &t.TokenHash, &expiresAt, &revokedAt, &replacedBy, &createdAt)
	t.ExpiresAt = expiresAt.String
	t.CreatedAt = createdAt.String
	if revokedAt.Valid {
		t.RevokedAt = &revokedAt.String
	}
	if replacedBy.Valid {
		t.ReplacedBy = &replacedBy.String
	}
	return t, err
}

func (r *RefreshTokenRepo1) Revoke(tokenHash, replacedByHash string) error {
	_, err := r.db.Exec("UPDATE refresh_tokens SET revoked_at = CURRENT_TIMESTAMP, replaced_by = ? WHERE token_hash = ?", replacedByHash, tokenHash)
	return err
}

func (r *RefreshTokenRepo1) RevokeAllForUser(userID int) error {
	_, err := r.db.Exec("UPDATE refresh_tokens SET revoked_at = CURRENT_TIMESTAMP WHERE user_id = ? AND revoked_at IS NULL", userID)
	return err
}
