package services

import (
	"AuthService/db/models"
	"AuthService/utils"
	"errors"
	"testing"
	"time"
)

type fakeRefreshTokenRepo struct {
	revokedHash string
	revokeErr   error
}

func (f *fakeRefreshTokenRepo) Create(int, string, time.Time) error { return nil }

func (f *fakeRefreshTokenRepo) GetByHash(string) (models.RefreshToken, error) {
	return models.RefreshToken{}, nil
}

func (f *fakeRefreshTokenRepo) Revoke(tokenHash, _ string) error {
	f.revokedHash = tokenHash
	return f.revokeErr
}

func (f *fakeRefreshTokenRepo) RevokeAllForUser(int) error { return nil }

func TestLogoutUserRevokesHashedRefreshToken(t *testing.T) {
	repo := &fakeRefreshTokenRepo{}
	service := &UserService1{RefreshTokenRepository: repo}

	if err := service.LogoutUser("refresh-value"); err != nil {
		t.Fatalf("LogoutUser returned error: %v", err)
	}
	if want := utils.HashRefreshToken("refresh-value"); repo.revokedHash != want {
		t.Fatalf("revoked hash = %q, want %q", repo.revokedHash, want)
	}
}

func TestLogoutUserReturnsRevokeError(t *testing.T) {
	failure := errors.New("db down")
	service := &UserService1{RefreshTokenRepository: &fakeRefreshTokenRepo{revokeErr: failure}}

	if err := service.LogoutUser("refresh-value"); !errors.Is(err, failure) {
		t.Fatalf("LogoutUser error = %v, want %v", err, failure)
	}
}
