package appbase

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// SECTION: Package Variables

var logMutex sync.Mutex

// SECTION: Package Functions

// FUNCTION: Public Function
func InitializeLogging(ctx *AppContext) {
	logsPath := filepath.Join(ctx.userAreaPath, "logs")

	if err := os.MkdirAll(logsPath, 0700); err != nil {
		return
	}

	removeExpiredLogs(logsPath)

	// TODO: Remove after verification.
	Info(ctx, "Logging test.")
	Warn(ctx, "Logging test.")
	Error(ctx, fmt.Errorf("First line.\r\nSecond line."))

	FrontendLog(ctx, "INFO", "Frontend logging test.")
	FrontendLog(ctx, "WARN", "Frontend logging test.")
	FrontendLog(ctx, "ERROR", "Frontend logging test.")
	FrontendLog(ctx, "DEBUG", "Frontend logging test.")
}

// FUNCTION: Public Function
func FrontendLog(ctx *AppContext, level string, message string) {
	switch level {
	case "INFO", "WARN", "ERROR":
		writeLog(ctx, level, "Frontend", message)
	}
}

// FUNCTION: Public Function
func Info(ctx *AppContext, message string) {
	writeLog(ctx, "INFO", "Backend", message)
}

// FUNCTION: Public Function
func Warn(ctx *AppContext, message string) {
	writeLog(ctx, "WARN", "Backend", message)
}

// FUNCTION: Public Function
func Error(ctx *AppContext, err error) {
	writeLog(ctx, "ERROR", "Backend", err.Error())
}

// FUNCTION: private Function
func writeLog(ctx *AppContext, level string, source string, message string) {
	logMutex.Lock()
	defer logMutex.Unlock()

	now := time.Now()
	fileName := "ariadne-" + now.Format("2006-01") + ".log"
	logPath := filepath.Join(ctx.userAreaPath, "logs", fileName)

	file, err := os.OpenFile(
		logPath,
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0600,
	)
	if err != nil {
		return
	}
	defer file.Close()

	message = strings.ReplaceAll(message, "\r", `\r`)
	message = strings.ReplaceAll(message, "\n", `\n`)

	line := fmt.Sprintf(
		"%s [%-5s] [%-8s] %s\n",
		now.Format("2006-01-02 15:04:05.000"),
		level,
		source,
		message,
	)

	_, _ = file.WriteString(line)
}

// FUNCTION: private Function
func removeExpiredLogs(logsPath string) {
	now := time.Now()
	cutoff := time.Date(
		now.Year(),
		now.Month()-11,
		1,
		0, 0, 0, 0,
		time.UTC,
	)

	entries, err := os.ReadDir(logsPath)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}

		name := entry.Name()
		month, err := time.Parse("ariadne-2006-01.log", name)
		if err != nil || month.Format("ariadne-2006-01.log") != name {
			continue
		}

		if month.Before(cutoff) {
			_ = os.Remove(filepath.Join(logsPath, name))
		}
	}
}
