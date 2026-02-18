package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

var (
	errorLogger *os.File
	logMutex    sync.Mutex
)

func InitErrorLogger(logPath string) error {
	dir := filepath.Dir(logPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create log directory: %w", err)
	}

	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("failed to open error log file: %w", err)
	}

	logMutex.Lock()
	defer logMutex.Unlock()
	errorLogger = f
	return nil
}

func LogError(err error) {
	if err == nil {
		return
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05.000")
	msg := fmt.Sprintf("[%s] ERROR: %v\n", timestamp, err)

	logMutex.Lock()
	if errorLogger != nil {
		_, _ = errorLogger.WriteString(msg)
	}
	logMutex.Unlock()

	_, _ = os.Stderr.WriteString(msg)
}

func CloseErrorLogger() {
	logMutex.Lock()
	defer logMutex.Unlock()
	if errorLogger != nil {
		_ = errorLogger.Close()
		errorLogger = nil
	}
}
