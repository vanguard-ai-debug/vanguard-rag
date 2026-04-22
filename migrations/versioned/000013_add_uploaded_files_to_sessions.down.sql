-- Remove uploaded_files column from sessions table
ALTER TABLE sessions DROP COLUMN IF EXISTS uploaded_files;
