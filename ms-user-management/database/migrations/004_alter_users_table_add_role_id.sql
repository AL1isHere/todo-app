-- ================================================================================
-- Migration: Alter Users Table - Add role_id Foreign Key
-- Description: Update users table to use role_id instead of role string
-- ================================================================================

-- Step 1: Add new role_id column (nullable for now)
ALTER TABLE users ADD COLUMN IF NOT EXISTS role_id INT;

-- Step 2: Migrate existing role data to role_id
UPDATE users SET role_id = (
    SELECT id FROM roles WHERE roles.name = users.role
) WHERE role_id IS NULL;

-- Step 3: Add foreign key constraint
ALTER TABLE users 
    ADD CONSTRAINT fk_users_role_id 
    FOREIGN KEY (role_id) 
    REFERENCES roles(id) 
    ON DELETE RESTRICT;

-- Step 4: Make role_id NOT NULL (after data migration)
ALTER TABLE users ALTER COLUMN role_id SET NOT NULL;

-- Step 5: Create index on role_id
CREATE INDEX idx_users_role_id ON users(role_id);

-- Step 6: Keep old role column for backward compatibility (optional)
-- If you want to remove it completely, uncomment the line below:
-- ALTER TABLE users DROP COLUMN role;

-- Add comment
COMMENT ON COLUMN users.role_id IS 'Foreign key to roles table';
