-- ================================================================================
-- Migration: Add username column to users table
-- Description: Add username field for login with username or email
-- ================================================================================

-- Step 1: Add username column (nullable for now)
ALTER TABLE users ADD COLUMN IF NOT EXISTS username VARCHAR(50);

-- Step 2: Generate default usernames for existing users (from email + id)
-- This ensures all users get unique usernames
UPDATE users 
SET username = LOWER(SPLIT_PART(email, '@', 1)) || '_' || id
WHERE username IS NULL;

-- Step 3: Create unique index on username (after data is populated)
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username ON users(username);

-- Step 4: Make username NOT NULL after data migration
ALTER TABLE users ALTER COLUMN username SET NOT NULL;

-- Add comment
COMMENT ON COLUMN users.username IS 'Username for login (unique, 3-50 characters)';

-- ================================================================================
-- Rollback (if needed):
-- ALTER TABLE users DROP COLUMN username;
-- DROP INDEX IF EXISTS idx_users_username;
-- ================================================================================
