-- ================================================================================
-- Migration: Create Permissions Table
-- Description: Create permissions table for fine-grained access control
-- ================================================================================

-- Create permissions table
CREATE TABLE IF NOT EXISTS permissions (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) UNIQUE NOT NULL,
    resource VARCHAR(50) NOT NULL,
    action VARCHAR(20) NOT NULL,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for better query performance
CREATE INDEX idx_permissions_name ON permissions(name);
CREATE INDEX idx_permissions_resource ON permissions(resource);
CREATE INDEX idx_permissions_action ON permissions(action);
CREATE INDEX idx_permissions_resource_action ON permissions(resource, action);

-- Insert default permissions for user management
INSERT INTO permissions (name, resource, action, description) VALUES
    -- User permissions
    ('users.read', 'users', 'read', 'View user information'),
    ('users.create', 'users', 'create', 'Create new users'),
    ('users.update', 'users', 'update', 'Update user information'),
    ('users.delete', 'users', 'delete', 'Delete users'),
    ('users.list', 'users', 'list', 'List all users'),
    
    -- Role permissions
    ('roles.read', 'roles', 'read', 'View role information'),
    ('roles.create', 'roles', 'create', 'Create new roles'),
    ('roles.update', 'roles', 'update', 'Update role information'),
    ('roles.delete', 'roles', 'delete', 'Delete roles'),
    ('roles.list', 'roles', 'list', 'List all roles'),
    ('roles.assign', 'roles', 'assign', 'Assign roles to users'),
    
    -- Permission permissions
    ('permissions.read', 'permissions', 'read', 'View permission information'),
    ('permissions.list', 'permissions', 'list', 'List all permissions'),
    ('permissions.assign', 'permissions', 'assign', 'Assign permissions to roles'),
    
    -- Profile permissions
    ('profile.read', 'profile', 'read', 'View own profile'),
    ('profile.update', 'profile', 'update', 'Update own profile'),
    
    -- Ticket permissions (for future ticketing system)
    ('tickets.read', 'tickets', 'read', 'View tickets'),
    ('tickets.create', 'tickets', 'create', 'Create new tickets'),
    ('tickets.update', 'tickets', 'update', 'Update tickets'),
    ('tickets.delete', 'tickets', 'delete', 'Delete tickets'),
    ('tickets.assign', 'tickets', 'assign', 'Assign tickets to agents'),
    ('tickets.close', 'tickets', 'close', 'Close tickets')
ON CONFLICT (name) DO NOTHING;

-- Add comments
COMMENT ON TABLE permissions IS 'Stores system permissions for RBAC';
COMMENT ON COLUMN permissions.resource IS 'Resource type (users, roles, tickets, etc.)';
COMMENT ON COLUMN permissions.action IS 'Action type (read, create, update, delete, etc.)';
