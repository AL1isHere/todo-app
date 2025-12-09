-- ================================================================================
-- ROLLBACK: Remove username column and index
-- Run this to rollback migration 005 if it fails
-- ================================================================================

-- Step 1: Drop the unique index
DROP INDEX IF EXISTS idx_users_username;

-- Step 2: Drop the username column
ALTER TABLE users DROP COLUMN IF EXISTS username;

-- ================================================================================
-- Done! Now you can re-run migration 005
-- ================================================================================
