-- Migration: 000012_update_existing_sessions_user_id (Down)
-- Description: Revert changes made by 000012_update_existing_sessions_user_id.up.sql
-- Note: This migration only updates data, so there's nothing to revert

DO $$ BEGIN RAISE NOTICE '[Migration 000012 Down] No action needed - data update migration'; END $$;
