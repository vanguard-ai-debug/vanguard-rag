package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/sirupsen/logrus"

	"github.com/gin-gonic/gin"
	"go.uber.org/dig"

	"github.com/aegisones/aegisrag/internal/config"
	"github.com/aegisones/aegisrag/internal/container"
	"github.com/aegisones/aegisrag/internal/logger"
	"github.com/aegisones/aegisrag/internal/types/interfaces"
)

func main() {
	// 加载环境变量（支持 .env 文件）
	loadEnvFile()

	// 初始化文件日志
	initFileLogger()

	// 设置 Gin 模式
	if os.Getenv("GIN_MODE") == "" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(os.Getenv("GIN_MODE"))
	}

	// 创建依赖注入容器
	c := dig.New()
	container.BuildContainer(c)

	// 启动服务器
	var r *gin.Engine
	var cfg *config.Config
	var cleaner interfaces.ResourceCleaner

	if err := c.Invoke(func(router *gin.Engine, config *config.Config, rc interfaces.ResourceCleaner) {
		r = router
		cfg = config
		cleaner = rc
	}); err != nil {
		log.Fatalf("Failed to initialize dependencies: %v", err)
	}

	// 创建 HTTP 服务器
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: r,
	}

	// 在 goroutine 中启动服务器
	go func() {
		logger.Infof(context.Background(), "Server starting on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 等待中断信号以优雅地关闭服务器
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Infof(context.Background(), "Shutting down server...")

	// 设置关闭超时
	shutdownTimeout := cfg.Server.ShutdownTimeout
	if shutdownTimeout == 0 {
		shutdownTimeout = 30 * time.Second
	}

	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	// 优雅关闭 HTTP 服务器
	if err := srv.Shutdown(ctx); err != nil {
		logger.Errorf(context.Background(), "Server forced to shutdown: %v", err)
	}

	// 清理资源
	if cleaner != nil {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		if errs := cleaner.Cleanup(cleanupCtx); len(errs) > 0 {
			logger.Errorf(context.Background(), "Errors during cleanup: %v", errs)
		}
	}

	logger.Infof(context.Background(), "Server exited")
}

// initFileLogger 初始化文件日志，日志同时写到终端和文件
func initFileLogger() {
	// 创建 logs 目录
	logsDir := "logs"
	if err := os.MkdirAll(logsDir, 0755); err != nil {
		log.Printf("[WARN] 无法创建日志目录 %s: %v", logsDir, err)
		return
	}

	// 创建带时间戳的日志文件
	timestamp := time.Now().Format("20060102_150405")
	logFile := filepath.Join(logsDir, fmt.Sprintf("server_%s.log", timestamp))
	f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Printf("[WARN] 无法创建日志文件 %s: %v", logFile, err)
		return
	}

	// 终端用彩色格式，文件用纯文本格式（无 ANSI 颜色码）
	logrus.SetFormatter(&logger.CustomFormatter{ForceColor: true})
	fileFormatter := &logger.CustomFormatter{ForceColor: false}

	// 使用 logger.AddHook 同时注入到全局单例和标准 logger
	logger.AddHook(&fileLogHook{file: f, formatter: fileFormatter})

	log.Printf("[INFO] 日志文件已创建: %s", logFile)
}

// fileLogHook 实现 logrus.Hook，将日志以纯文本格式写入文件
type fileLogHook struct {
	file      *os.File
	formatter logrus.Formatter
}

func (h *fileLogHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

func (h *fileLogHook) Fire(entry *logrus.Entry) error {
	line, err := h.formatter.Format(entry)
	if err != nil {
		return err
	}
	_, err = h.file.Write(line)
	return err
}

// loadEnvFile 加载 .env 文件
// 支持从当前目录或可执行文件同目录加载
func loadEnvFile() {
	// 尝试从当前目录加载
	if _, err := os.Stat(".env"); err == nil {
		loadEnvFromFile(".env")
		return
	}

	// 尝试从可执行文件同目录加载
	if exePath, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exePath)
		envPath := filepath.Join(exeDir, ".env")
		if _, err := os.Stat(envPath); err == nil {
			loadEnvFromFile(envPath)
		}
	}
}

// loadEnvFromFile 从文件加载环境变量（简单实现）
func loadEnvFromFile(filename string) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			key := strings.TrimSpace(parts[0])
			value := strings.TrimSpace(parts[1])
			// 移除引号
			if len(value) > 0 && (value[0] == '"' || value[0] == '\'') {
				value = value[1 : len(value)-1]
			}
			if os.Getenv(key) == "" {
				os.Setenv(key, value)
			}
		}
	}
}
