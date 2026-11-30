-- +goose Up
ALTER TABLE users
    ADD COLUMN refresh_token_hash CHAR(64) NULL UNIQUE,
    ADD COLUMN refresh_token_expires_at TIMESTAMP NULL;

-- +goose Down
ALTER TABLE users
    DROP COLUMN refresh_token_hash,
    DROP COLUMN refresh_token_expires_at;
