-- +goose Up
-- keep the oldest row per duplicate email, drop the rest (they are confirmed-duplicate signups)
DELETE u1
FROM users u1
    INNER JOIN users u2 ON u1.email = u2.email
    AND u1.id > u2.id;

ALTER TABLE users MODIFY email VARCHAR(255) NOT NULL;

ALTER TABLE users ADD UNIQUE KEY uq_users_email (email);

-- +goose Down
ALTER TABLE users DROP KEY uq_users_email;

ALTER TABLE users MODIFY email TEXT;