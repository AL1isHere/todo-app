-- Migration: Remove role check constraint to support custom roles
-- Date: 2025-12-10
-- Description: Remove the check constraint that limits role column to only system roles
--              This allows custom role names while maintaining backward compatibility

-- Drop the constraint
ALTER TABLE users DROP CONSTRAINT IF EXISTS chk_users_role;

-- Increase varchar size for role column to support longer custom role names
ALTER TABLE users ALTER COLUMN role TYPE varchar(50);

-- Verify changes
-- SELECT column_name, data_type, character_maximum_length 
-- FROM information_schema.columns 
-- WHERE table_name = 'users' AND column_name = 'role';
