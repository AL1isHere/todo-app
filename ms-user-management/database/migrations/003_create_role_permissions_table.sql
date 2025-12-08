-- ================================================================================
-- Migration: Create Role Permissions Junction Table
-- Description: Maps roles to permissions (many-to-many relationship)
-- ================================================================================

-- Create role_permissions junction table
CREATE TABLE IF NOT EXISTS role_permissions (
    role_id INT NOT NULL,
    permission_id INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (role_id, permission_id),
    FOREIGN KEY (role_id) REFERENCES roles(id) ON DELETE CASCADE,
    FOREIGN KEY (permission_id) REFERENCES permissions(id) ON DELETE CASCADE
);

-- Create indexes for better query performance
CREATE INDEX idx_role_permissions_role_id ON role_permissions(role_id);
CREATE INDEX idx_role_permissions_permission_id ON role_permissions(permission_id);

-- ================================================================================
-- Assign Permissions to Roles
-- ================================================================================

-- Customer permissions (basic access)
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.name = 'customer' AND p.name IN (
    'profile.read',
    'profile.update',
    'tickets.read',
    'tickets.create'
)
ON CONFLICT DO NOTHING;

-- Agent permissions (customer + ticket management)
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.name = 'agent' AND p.name IN (
    'profile.read',
    'profile.update',
    'tickets.read',
    'tickets.create',
    'tickets.update',
    'tickets.assign',
    'tickets.close',
    'users.read',
    'users.list'
)
ON CONFLICT DO NOTHING;

-- Admin permissions (agent + user management)
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.name = 'admin' AND p.name IN (
    'profile.read',
    'profile.update',
    'users.read',
    'users.create',
    'users.update',
    'users.delete',
    'users.list',
    'tickets.read',
    'tickets.create',
    'tickets.update',
    'tickets.delete',
    'tickets.assign',
    'tickets.close',
    'roles.read',
    'roles.list'
)
ON CONFLICT DO NOTHING;

-- Super Admin permissions (ALL permissions)
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.name = 'super_admin'
ON CONFLICT DO NOTHING;

-- Add comment
COMMENT ON TABLE role_permissions IS 'Junction table mapping roles to permissions';
