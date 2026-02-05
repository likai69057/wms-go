package logger

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"gopkg.in/natefinch/lumberjack.v2"
)

// Config holds logger configuration
type Config struct {
	Level      string // debug, info, warn, error
	Filename   string // log file path
	MaxSize    int    // max size in MB before rotation
	MaxBackups int    // max number of old log files to keep
	MaxAge     int    // max days to retain old log files
	Compress   bool   // compress rotated files
}

var (
	logFile   *lumberjack.Logger
	logWriter io.Writer
)

// Init initializes the logger
func Init(cfg *Config) error {
	// Create logs directory if not exists
	logDir := filepath.Dir(cfg.Filename)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory: %w", err)
	}

	// Setup log rotation
	logFile = &lumberjack.Logger{
		Filename:   cfg.Filename,
		MaxSize:    cfg.MaxSize,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,
		Compress:   cfg.Compress,
		LocalTime:  true,
	}

	// Write to both file and stdout
	logWriter = io.MultiWriter(os.Stdout, logFile)

	return nil
}

// GetWriter returns the log writer
func GetWriter() io.Writer {
	if logWriter == nil {
		return os.Stdout
	}
	return logWriter
}

// Close closes the log file
func Close() error {
	if logFile != nil {
		return logFile.Close()
	}
	return nil
}

// Info logs info level message
func Info(format string, args ...interface{}) {
	log("INFO", format, args...)
}

// Debug logs debug level message
func Debug(format string, args ...interface{}) {
	log("DEBUG", format, args...)
}

// Warn logs warning level message
func Warn(format string, args ...interface{}) {
	log("WARN", format, args...)
}

// Error logs error level message
func Error(format string, args ...interface{}) {
	log("ERROR", format, args...)
}

func log(level, format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	msg := fmt.Sprintf(format, args...)
	output := fmt.Sprintf("[%s] [%s] %s\n", timestamp, level, msg)

	writer := GetWriter()
	writer.Write([]byte(output))
}

// GinLogger returns a gin middleware for logging HTTP requests
func GinLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		clientIP := c.ClientIP()
		method := c.Request.Method
		statusCode := c.Writer.Status()

		if query != "" {
			path = path + "?" + query
		}

		Info("[HTTP] %d | %13v | %15s | %-7s %s",
			statusCode,
			latency,
			clientIP,
			method,
			path,
		)
	}
}
