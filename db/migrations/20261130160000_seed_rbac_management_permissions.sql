-- +goose Up
INSERT INTO permissions (name, `desc`, resource, action) VALUES
    ('role:read', 'Read roles', 'role', 'read'),
    ('role:write', 'Create or update roles and assignments', 'role', 'write'),
    ('role:delete', 'Delete roles', 'role', 'delete'),
    ('permission:read', 'Read permissions', 'permission', 'read'),
    ('permission:write', 'Create or update permissions and assignments', 'permission', 'write'),
    ('permission:delete', 'Delete permissions', 'permission', 'delete');

INSERT INTO role_permissions (role_id, permission_id)
SELECT roles.id, permissions.id
FROM roles JOIN permissions ON permissions.name IN (
    'role:read', 'role:write', 'role:delete',
    'permission:read', 'permission:write', 'permission:delete'
)
WHERE roles.name = 'admin';

-- +goose Down
DELETE FROM permissions WHERE name IN (
    'role:read', 'role:write', 'role:delete',
    'permission:read', 'permission:write', 'permission:delete'
);