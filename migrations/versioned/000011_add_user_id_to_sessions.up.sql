-- Migration: 000011_add_user_id_to_sessions
-- Description: Add user_id field to sessions table to support user-level session isolation within a tenant

DO $$ BEGIN RAISE NOTICE '[Migration 000011] Starting add user_id to sessions migration...'; END $$;

-- Add user_id column to sessions table
DO $$ BEGIN RAISE NOTICE '[Migration 000011] Adding user_id column to sessions table'; END $$;
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS user_id VARCHAR(100);

-- For existing sessions without user_id, set a default value based on tenant_id
-- This ensures backward compatibility for existing data
-- Note: This is a temporary default, actual user_id should be set by the application
DO $$ BEGIN RAISE NOTICE '[Migration 000011] Setting default user_id for existing sessions'; END $$;
UPDATE sessions SET user_id = 'default_user_' || tenant_id::text WHERE user_id IS NULL;

-- Create index on user_id for better query performance
DO $$ BEGIN RAISE NOTICE '[Migration 000011] Creating index on user_id'; END $$;
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);

-- Create composite index on tenant_id and user_id for better query performance
DO $$ BEGIN RAISE NOTICE '[Migration 000011] Creating composite index on tenant_id and user_id'; END $$;
CREATE INDEX IF NOT EXISTS idx_sessions_tenant_user ON sessions(tenant_id, user_id);

-- Add comment
COMMENT ON COLUMN sessions.user_id IS 'External platform user ID (e.g., from test platform). Used to isolate sessions per user within a tenant.';

DO $$ BEGIN RAISE NOTICE '[Migration 000011] Completed add user_id to sessions migration'; END $$;
