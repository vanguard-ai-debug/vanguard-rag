-- Migration: 000011_add_user_id_to_sessions (Down)
-- Description: Revert changes made by 000011_add_user_id_to_sessions.up.sql
-- Note: This migration was removed but the database may still have version 11 applied
-- This down migration is a placeholder to allow migration system to work properly

DO $$ BEGIN RAISE NOTICE '[Migration 000011 Down] Starting revert add user_id to sessions migration...'; END $$;

-- Drop composite index on tenant_id and user_id
DO $$ BEGIN RAISE NOTICE '[Migration 000011 Down] Dropping composite index on tenant_id and user_id'; END $$;
DROP INDEX IF EXISTS idx_sessions_tenant_user;

-- Drop index on user_id
DO $$ BEGIN RAISE NOTICE '[Migration 000011 Down] Dropping index on user_id'; END $$;
DROP INDEX IF EXISTS idx_sessions_user_id;

-- Drop user_id column from sessions table
DO $$ BEGIN RAISE NOTICE '[Migration 000011 Down] Dropping user_id column from sessions table'; END $$;
ALTER TABLE sessions DROP COLUMN IF EXISTS user_id;

DO $$ BEGIN RAISE NOTICE '[Migration 000011 Down] Completed revert add user_id to sessions migration'; END $$;
