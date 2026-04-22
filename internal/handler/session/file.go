package session

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/aegisones/aegisrag/docreader/proto"
	"github.com/aegisones/aegisrag/internal/errors"
	"github.com/aegisones/aegisrag/internal/logger"
	"github.com/aegisones/aegisrag/internal/types"
	secutils "github.com/aegisones/aegisrag/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// isImageType checks whether the file extension is an image type
func isImageType(ext string) bool {
	switch ext {
	case "jpg", "jpeg", "png", "gif", "webp", "bmp", "svg", "tiff":
		return true
	default:
		return false
	}
}

// getVLMConfig 获取第一个可用的 VLLM 模型配置
func (h *Handler) getVLMConfig(c *gin.Context) *proto.VLMConfig {
	ctx := c.Request.Context()
	if h.modelService == nil {
		return nil
	}
	models, err := h.modelService.ListModelsByType(ctx, types.ModelTypeVLLM)
	if err != nil || len(models) == 0 {
		logger.Warnf(ctx, "No VLLM model found for image parsing: %v", err)
		return nil
	}
	model := models[0]
	interfaceType := model.Parameters.InterfaceType
	if interfaceType == "" {
		interfaceType = "openai"
	}
	return &proto.VLMConfig{
		ModelName:     model.Name,
		BaseUrl:       model.Parameters.BaseURL,
		ApiKey:        model.Parameters.APIKey,
		InterfaceType: interfaceType,
	}
}

// getStorageConfig 从环境变量构建 Storage config (支持 S3 和 MinIO)
func getStorageConfig() *proto.StorageConfig {
	endpoint := os.Getenv("S3_ENDPOINT")
	if endpoint == "" {
		endpoint = os.Getenv("MINIO_ENDPOINT")
	}
	accessKey := os.Getenv("S3_ACCESS_KEY_ID")
	if accessKey == "" {
		accessKey = os.Getenv("MINIO_ACCESS_KEY_ID")
	}
	secretKey := os.Getenv("S3_SECRET_ACCESS_KEY")
	if secretKey == "" {
		secretKey = os.Getenv("MINIO_SECRET_ACCESS_KEY")
	}
	bucket := os.Getenv("S3_BUCKET_NAME")
	if bucket == "" {
		bucket = os.Getenv("MINIO_BUCKET_NAME")
	}
	
	if endpoint == "" || accessKey == "" || secretKey == "" || bucket == "" {
		return nil
	}
	return &proto.StorageConfig{
		Provider:        proto.StorageProvider_MINIO, // DocReader 统一处理为 MINIO 兼容层
		BucketName:      bucket,
		AccessKeyId:     accessKey,
		SecretAccessKey: secretKey,
		PathPrefix:      endpoint, // docReader 目前需要知道 endpoint
	}
}

// UploadSessionFile godoc
// @Summary      上传会话文件（自动解析）
// @Description  上传文件到会话，自动解析内容并存入会话上下文。文档提取文本，图片通过 VLM 多模态解析。
// @Tags         会话
// @Accept       multipart/form-data
// @Produce      json
// @Param        session_id path      string                true  "会话ID"
// @Param        file       formData  file                  true  "文件"
// @Success      200        {object}  map[string]interface{} "上传结果"
// @Failure      400        {object}  errors.AppError        "请求参数错误"
// @Failure      404        {object}  errors.AppError        "会话不存在"
// @Security     Bearer
// @Security     ApiKeyAuth
// @Router       /sessions/{session_id}/files [post]
func (h *Handler) UploadSessionFile(c *gin.Context) {
	ctx := c.Request.Context()

	// 1. Get Session ID
	sessionID := secutils.SanitizeForLog(c.Param("session_id"))
	if sessionID == "" {
		logger.Error(ctx, "Session ID is empty")
		c.Error(errors.NewBadRequestError(errors.ErrInvalidSessionID.Error()))
		return
	}

	// 2. Validate Tenant and User
	tenantID, exists := c.Get(types.TenantIDContextKey.String())
	if !exists {
		logger.Error(ctx, "Failed to get tenant ID")
		c.Error(errors.NewUnauthorizedError("Unauthorized"))
		return
	}
	userID, exists := c.Get(types.UserIDContextKey.String())
	if !exists {
		logger.Error(ctx, "Failed to get user ID")
		c.Error(errors.NewUnauthorizedError("Unauthorized"))
		return
	}

	// 3. Verify Session Ownership
	session, err := h.sessionService.GetSession(ctx, sessionID)
	if err != nil {
		if err == errors.ErrSessionNotFound {
			logger.Warnf(ctx, "Session not found, ID: %s", sessionID)
			c.Error(errors.NewNotFoundError(err.Error()))
			return
		}
		logger.ErrorWithFields(ctx, err, nil)
		c.Error(errors.NewInternalServerError(err.Error()))
		return
	}
	if session.TenantID != tenantID.(uint64) || session.UserID != userID.(string) {
		logger.Warnf(ctx, "Session ownership mismatch")
		c.Error(errors.NewForbiddenError("Session does not belong to user"))
		return
	}

	// 4. Get File
	file, err := c.FormFile("file")
	if err != nil {
		logger.Error(ctx, "Failed to get file from request", err)
		c.Error(errors.NewBadRequestError("File is required"))
		return
	}

	// 5. Determine file type
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(file.Filename), "."))
	fileID := uuid.New().String()

	// 6. Save file to MinIO
	folderID := "session_uploads/" + sessionID
	logger.Infof(ctx, "Saving file %s to storage for session %s", file.Filename, sessionID)

	filePath, err := h.fileService.SaveFile(ctx, file, tenantID.(uint64), folderID)
	if err != nil {
		logger.ErrorWithFields(ctx, err, nil)
		c.Error(errors.NewInternalServerError("Failed to save file"))
		return
	}

	// 7. Read file content for docReader parsing
	uploadedFile := types.UploadedFile{
		ID:       fileID,
		FileName: file.Filename,
		FileType: ext,
		FilePath: filePath,
	}

	if h.docReaderClient == nil {
		// docReader 未配置，保存但不解析
		logger.Warn(ctx, "DocReader not configured, storing file without parsing")
		if isImageType(ext) {
			// 图片回退：获取 URL 供前端显示
			fileURL, _ := h.fileService.GetFileURL(ctx, filePath)
			uploadedFile.ImageURL = fileURL
		} else {
			uploadedFile.Content = "[文件已上传但解析服务未配置: " + file.Filename + "]"
		}
	} else {
		// Read file content
		src, err := file.Open()
		if err != nil {
			logger.ErrorWithFields(ctx, err, nil)
			c.Error(errors.NewInternalServerError("Failed to open file"))
			return
		}
		defer src.Close()

		contentBytes, err := io.ReadAll(src)
		if err != nil {
			logger.ErrorWithFields(ctx, err, nil)
			c.Error(errors.NewInternalServerError("Failed to read file"))
			return
		}

		// Build ReadConfig
		readConfig := &proto.ReadConfig{
			ChunkSize:    0,
			ChunkOverlap: 0,
		}

		// 图片文件：获取 URL 并启用多模态解析（通过 VLM 模型理解图片内容）
		if isImageType(ext) {
			// Always store image URL so Agent can access it later
			fileURL, _ := h.fileService.GetFileURL(ctx, filePath)
			uploadedFile.ImageURL = fileURL

			vlmConfig := h.getVLMConfig(c)
			storageConfig := getStorageConfig()
			if vlmConfig != nil {
				readConfig.EnableMultimodal = true
				readConfig.VlmConfig = vlmConfig
				readConfig.StorageConfig = storageConfig
				logger.Infof(ctx, "Image will be parsed with VLM model: %s", vlmConfig.ModelName)
			} else {
				logger.Warn(ctx, "No VLM model configured, image stored with URL only")
			}
		}

		// 调用 docReader 解析（文档或多模态图片）
		logger.Infof(ctx, "Parsing file via docReader: %s (%s)", file.Filename, ext)
		resp, err := h.docReaderClient.ReadFromFile(ctx, &proto.ReadFromFileRequest{
			FileContent: contentBytes,
			FileName:    file.Filename,
			FileType:    ext,
			ReadConfig:  readConfig,
			RequestId:   fileID,
		})
		if err != nil {
			logger.Warnf(ctx, "DocReader failed to parse file: %v", err)
			if isImageType(ext) {
				// 图片解析失败，回退到 URL 模式
				fileURL, _ := h.fileService.GetFileURL(ctx, filePath)
				uploadedFile.ImageURL = fileURL
				uploadedFile.Content = "[图片 VLM 解析失败，已保留原始 URL]"
			} else {
				uploadedFile.Content = "[文件解析失败: " + file.Filename + "]"
			}
		} else {
			// Concatenate all chunks into full text
			var sb strings.Builder
			for _, chunk := range resp.GetChunks() {
				if chunk.GetContent() != "" {
					if sb.Len() > 0 {
						sb.WriteString("\n")
					}
					sb.WriteString(chunk.GetContent())
				}
				for _, img := range chunk.GetImages() {
					if img.GetCaption() != "" {
						sb.WriteString("\n[图片解析内容]: ")
						sb.WriteString(img.GetCaption())
					}
					if img.GetOcrText() != "" {
						sb.WriteString("\n[图片文字识别]: ")
						sb.WriteString(img.GetOcrText())
					}
				}
			}
			uploadedFile.Content = sb.String()
			logger.Infof(ctx, "File parsed successfully: %s, extracted %d chars", file.Filename, len(uploadedFile.Content))
		}
	}

	// 8. Append to session's UploadedFiles and save
	session.UploadedFiles = append(session.UploadedFiles, uploadedFile)
	if err := h.sessionService.UpdateSession(ctx, session); err != nil {
		logger.ErrorWithFields(ctx, err, nil)
		c.Error(errors.NewInternalServerError("Failed to update session with uploaded file"))
		return
	}

	// 9. Return result
	resultData := gin.H{
		"file_id":   fileID,
		"file_name": file.Filename,
		"file_type": ext,
	}
	if uploadedFile.ImageURL != "" {
		resultData["image_url"] = uploadedFile.ImageURL
	}
	if uploadedFile.Content != "" {
		preview := uploadedFile.Content
		if len(preview) > 200 {
			preview = preview[:200] + "..."
		}
		resultData["content_preview"] = preview
		resultData["content_length"] = len(uploadedFile.Content)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    resultData,
	})
}
