-- ================================================================================
-- Migration: Create Roles Table
-- Description: Create roles table for RBAC system
-- ================================================================================

-- Create roles table
CREATE TABLE IF NOT EXISTS roles (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL,
    description TEXT,
    level INT NOT NULL DEFAULT 1,
    is_system_role BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for better query performance
CREATE INDEX idx_roles_name ON roles(name);
CREATE INDEX idx_roles_level ON roles(level);

-- Insert default system roles
INSERT INTO roles (name, description, level, is_system_role) VALUES
    ('customer', 'Regular customer user with basic access', 1, TRUE),
    ('agent', 'Support agent with ticket management access', 2, TRUE),
    ('admin', 'System administrator with user management access', 3, TRUE),
    ('super_admin', 'Super administrator with full system access', 4, TRUE)
ON CONFLICT (name) DO NOTHING;

-- Create function to automatically update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger to update updated_at on roles table
CREATE TRIGGER update_roles_updated_at
    BEFORE UPDATE ON roles
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Add comment to table
COMMENT ON TABLE roles IS 'Stores user roles for RBAC system';
COMMENT ON COLUMN roles.level IS 'Role hierarchy level (1=lowest, 4=highest)';
COMMENT ON COLUMN roles.is_system_role IS 'Prevents deletion of core system roles';
