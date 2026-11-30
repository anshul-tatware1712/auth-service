-- +goose Up
ALTER TABLE users ADD COLUMN role_id INT,
	ADD CONSTRAINT fk_users_role FOREIGN KEY (role_id) REFERENCES roles(id);

-- +goose Down
ALTER TABLE users DROP FOREIGN KEY fk_users_role, DROP COLUMN role_id;
