-- +goose Up
CREATE TABLE IF NOT EXISTS role_permissions (
    role_id INT NOT NULL,
    permission_id INT NOT NULL,
    PRIMARY KEY (role_id, permission_id),
    FOREIGN KEY (role_id) REFERENCES roles (id) ON DELETE CASCADE,
    FOREIGN KEY (permission_id) REFERENCES permissions (id) ON DELETE CASCADE
);

-- admin gets all permissions
INSERT INTO
    role_permissions (role_id, permission_id)
SELECT (
        SELECT id
        FROM roles
        WHERE
            name = 'admin'
    ), id
FROM permissions;

-- user gets read/write only
INSERT INTO
    role_permissions (role_id, permission_id)
SELECT (
        SELECT id
        FROM roles
        WHERE
            name = 'user'
    ), id
FROM permissions
WHERE
    name IN ('user:read', 'user:write');

-- +goose Down
DROP TABLE IF EXISTS role_permissions;