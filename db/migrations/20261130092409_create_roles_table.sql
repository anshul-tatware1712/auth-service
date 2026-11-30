-- +goose Up
CREATE TABLE IF NOT EXISTS roles (
    id INT NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE,
    `desc` VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

INSERT INTO
    roles (name, `desc`)
VALUES (
        'admin',
        'Full access to all resources'
    ),
    (
        'user',
        'Standard user access'
    );

-- +goose Down
DROP TABLE IF EXISTS roles;