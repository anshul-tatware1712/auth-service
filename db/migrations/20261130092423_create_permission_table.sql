-- +goose Up
CREATE TABLE IF NOT EXISTS permissions (
    id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    `desc` VARCHAR(255) NOT NULL,
    resource VARCHAR(255) NOT NULL,
    action VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO
    permissions (
        name,
        `desc`,
        resource,
        action
    )
VALUES (
        'user:read',
        'Read user data',
        'user',
        'read'
    ),
    (
        'user:write',
        'Create or update user data',
        'user',
        'write'
    ),
    (
        'user:delete',
        'Delete user data',
        'user',
        'delete'
    );

-- +goose Down
DROP TABLE IF EXISTS permissions;