package chatpipline

import (
	"context"
	"strings"
	"time"

	"github.com/aegisones/aegisrag/internal/common"
	"github.com/aegisones/aegisrag/internal/logger"
	"github.com/aegisones/aegisrag/internal/models/chat"
	"github.com/aegisones/aegisrag/internal/types"
	"github.com/aegisones/aegisrag/internal/types/interfaces"
)

// pipelineInfo logs pipeline info level entries.
func pipelineInfo(ctx context.Context, stage, action string, fields map[string]interface{}) {
	common.PipelineInfo(ctx, stage, action, fields)
}

// pipelineWarn logs pipeline warning level entries.
func pipelineWarn(ctx context.Context, stage, action string, fields map[string]interface{}) {
	common.PipelineWarn(ctx, stage, action, fields)
}

// pipelineError logs pipeline error level entries.
func pipelineError(ctx context.Context, stage, action string, fields map[string]interface{}) {
	common.PipelineError(ctx, stage, action, fields)
}

// prepareChatModel shared logic to prepare chat model and options
// it gets the chat model and sets up the chat options based on the chat manage.
func prepareChatModel(ctx context.Context, modelService interfaces.ModelService,
	chatManage *types.ChatManage,
) (chat.Chat, *chat.ChatOptions, error) {
	chatModel, err := modelService.GetChatModel(ctx, chatManage.ChatModelID)
	if err != nil {
		logger.Errorf(ctx, "Failed to get chat model: %v", err)
		return nil, nil, err
	}

	opt := &chat.ChatOptions{
		Temperature:         chatManage.SummaryConfig.Temperature,
		TopP:                chatManage.SummaryConfig.TopP,
		Seed:                chatManage.SummaryConfig.Seed,
		MaxTokens:           chatManage.SummaryConfig.MaxTokens,
		MaxCompletionTokens: chatManage.SummaryConfig.MaxCompletionTokens,
		FrequencyPenalty:    chatManage.SummaryConfig.FrequencyPenalty,
		PresencePenalty:     chatManage.SummaryConfig.PresencePenalty,
		Thinking:            chatManage.SummaryConfig.Thinking,
	}

	return chatModel, opt, nil
}

// prepareMessagesWithHistory prepare complete messages including history
func prepareMessagesWithHistory(chatManage *types.ChatManage) []chat.Message {
	// Replace placeholders in system prompt
	systemPrompt := renderSystemPromptPlaceholders(chatManage.SummaryConfig.Prompt)
	
	chatMessages := []chat.Message{
		{Role: "system", Content: systemPrompt},
	}

	// Add conversation history (already limited by maxRounds in load_history/rewrite plugins)
	for _, history := range chatManage.History {
		chatMessages = append(chatMessages, chat.Message{Role: "user", Content: history.Query})
		chatMessages = append(chatMessages, chat.Message{Role: "assistant", Content: history.Answer})
	}

	// Build user content: include parsed document text as context if available
	userContent := chatManage.UserContent
	if chatManage.FileContent != "" {
		userContent = "以下是用户上传的文件内容，请结合这些内容来回答问题：\n\n" +
			chatManage.FileContent + "\n\n---\n用户问题：" + chatManage.UserContent
	}

	// Add current user message (with optional multi-modal content for images)
	if len(chatManage.FileURLs) > 0 {
		// Build multi-modal message with text + image URLs
		parts := []chat.ContentPart{
			{Type: "text", Text: userContent},
		}
		for _, fileURL := range chatManage.FileURLs {
			parts = append(parts, chat.ContentPart{
				Type:     "image_url",
				ImageURL: &chat.ImageURLPart{URL: fileURL},
			})
		}
		chatMessages = append(chatMessages, chat.Message{
			Role:         "user",
			ContentParts: parts,
		})
	} else {
		chatMessages = append(chatMessages, chat.Message{Role: "user", Content: userContent})
	}

	return chatMessages
}

// renderSystemPromptPlaceholders replaces placeholders in system prompt
// Supported placeholders:
//   - {{current_time}} -> current time in RFC3339 format
func renderSystemPromptPlaceholders(prompt string) string {
	result := prompt
	
	// Replace {{current_time}} placeholder
	if strings.Contains(result, "{{current_time}}") {
		currentTime := time.Now().Format(time.RFC3339)
		result = strings.ReplaceAll(result, "{{current_time}}", currentTime)
	}
	
	return result
}
