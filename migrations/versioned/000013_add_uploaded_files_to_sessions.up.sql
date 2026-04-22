-- Add uploaded_files column to sessions table for storing parsed file content
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS uploaded_files JSONB DEFAULT '[]';

-- Add comment
COMMENT ON COLUMN sessions.uploaded_files IS 'Uploaded files with parsed content (documents: text, images: URL)';
