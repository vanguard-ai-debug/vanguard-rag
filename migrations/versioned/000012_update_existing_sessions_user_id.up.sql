-- Migration: 000012_update_existing_sessions_user_id
-- Description: Update existing sessions to set user_id for backward compatibility

DO $$ BEGIN RAISE NOTICE '[Migration 000012] Starting update existing sessions user_id migration...'; END $$;

-- For existing sessions without user_id, set a default value based on tenant_id
-- This ensures backward compatibility for existing data
-- Note: This is a temporary default, actual user_id should be set by the application
DO $$ BEGIN RAISE NOTICE '[Migration 000012] Setting default user_id for existing sessions'; END $$;
UPDATE sessions SET user_id = 'default_user_' || tenant_id::text WHERE user_id IS NULL OR user_id = '';

DO $$ BEGIN RAISE NOTICE '[Migration 000012] Completed update existing sessions user_id migration'; END $$;
