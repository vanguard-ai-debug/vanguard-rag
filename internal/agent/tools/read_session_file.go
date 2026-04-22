package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/aegisones/aegisrag/internal/types"
	"gorm.io/gorm"
)



// ReadSessionFileTool allows the agent to read content of files uploaded in the current session
type ReadSessionFileTool struct {
	db        *gorm.DB
	sessionID string
}

// NewReadSessionFileTool creates a new read_session_file tool
func NewReadSessionFileTool(db *gorm.DB, sessionID string) *ReadSessionFileTool {
	return &ReadSessionFileTool{
		db:        db,
		sessionID: sessionID,
	}
}

func (t *ReadSessionFileTool) Name() string {
	return ToolReadSessionFile
}

func (t *ReadSessionFileTool) Description() string {
	return "Read the content of a file uploaded by the user in the current session. " +
		"Use this tool when you need to access the text content of a file mentioned in the 'Available Session Files' list. " +
		"Input should be the exact or partial file name."
}

func (t *ReadSessionFileTool) Parameters() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"file_name": {
				"type": "string",
				"description": "The name or ID of the file to read (e.g., 'report.pdf' or file ID)"
			}
		},
		"required": ["file_name"]
	}`)
}

func (t *ReadSessionFileTool) Execute(ctx context.Context, args json.RawMessage) (*types.ToolResult, error) {
	var input struct {
		FileName string `json:"file_name"`
	}
	if err := json.Unmarshal(args, &input); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}

	if input.FileName == "" {
		return nil, fmt.Errorf("file_name is required")
	}

	// Fetch session to get uploaded files
	// We use a raw query or simple struct to avoid circular dependencies if we used models.Session
	// But using types.Session is better if available.
	// We assume types.Session struct has UploadedFiles field as defined in types/session.go
	
	type SessionSubset struct {
		UploadedFiles types.UploadedFiles `gorm:"type:jsonb"`
	}
	
	var session SessionSubset
	if err := t.db.Table("sessions").Select("uploaded_files").Where("id = ?", t.sessionID).First(&session).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return &types.ToolResult{
				Success: false,
				Error:   "Session not found",
			}, nil
		}
		return nil, fmt.Errorf("failed to fetch session: %w", err)
	}

	if len(session.UploadedFiles) == 0 {
		return &types.ToolResult{
			Success: false,
			Error:   "No files uploaded in this session",
		}, nil
	}

	// Search for file (iterate backwards to match latest uploads first)
	var matchedFile *types.UploadedFile
	// Try exact match first
	for i := len(session.UploadedFiles) - 1; i >= 0; i-- {
		f := session.UploadedFiles[i]
		if f.FileName == input.FileName || f.ID == input.FileName {
			file := f // copy
			matchedFile = &file
			break
		}
	}
 
	// If no exact match, try partial match (case insensitive, backwards)
	if matchedFile == nil {
		lowerInput := strings.ToLower(input.FileName)
		for i := len(session.UploadedFiles) - 1; i >= 0; i-- {
			f := session.UploadedFiles[i]
			if strings.Contains(strings.ToLower(f.FileName), lowerInput) {
				file := f
				matchedFile = &file
				break
			}
		}
	}

	if matchedFile == nil {
		// List available files for helpful error message
		var available []string
		for _, f := range session.UploadedFiles {
			available = append(available, f.FileName)
		}
		return &types.ToolResult{
			Success: false,
			Error:   fmt.Sprintf("File '%s' not found. Available files: %s", input.FileName, strings.Join(available, ", ")),
		}, nil
	}

	// Return content
	content := matchedFile.Content
	if content == "" {
		if matchedFile.ImageURL != "" {
			return &types.ToolResult{
				Success: true,
				Output:  fmt.Sprintf("[Image File: %s] URL: %s (This is an image, content analysis requires multimodal capabilities)", matchedFile.FileName, matchedFile.ImageURL),
			}, nil
		}
		return &types.ToolResult{
			Success: true,
			Output:  "[Empty Content]",
		}, nil
	}

	// Check content size - though tool return value can be large, we might want to warn if it's HUGE
	// For now, return as is. The agent engine will handle it (truncation in history if needed).
	return &types.ToolResult{
		Success: true,
		Output:  content,
	}, nil
}
