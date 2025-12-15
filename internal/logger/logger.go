package logger

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"linkedin-automation/internal/config"
)

// Logger is a small structured logger used by the scaffold. It is not a full
// production logging implementation but demonstrates leveled, contextual logs.
type Logger struct {
	level int
	mu    sync.Mutex
	out   *log.Logger
}

// levels
const (
	levelDebug = iota
	levelInfo
	levelWarn
	levelError
)

// New creates a new Logger from the provided LoggingConfig.
func New(cfg config.LoggingConfig) *Logger {
	l := &Logger{
		level: parseLevel(cfg.Level),
		out:   log.New(os.Stdout, "", 0), // we add timestamps manually
	}
	return l
}

func parseLevel(s string) int {
	switch s {
	case "debug", "DEBUG", "Debug":
		return levelDebug
	case "warn", "WARN", "Warn":
		return levelWarn
	case "error", "ERROR", "Error":
		return levelError
	default:
		return levelInfo
	}
}

// logWithLevel writes a JSON-ish single-line log with level and key-values.
func (l *Logger) logWithLevel(levelName string, kv ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry := map[string]interface{}{
		"time":  time.Now().UTC().Format(time.RFC3339Nano),
		"level": levelName,
		"msg":   "",
	}

	// Accept alternating key/value pairs for simple context
	for i := 0; i < len(kv); i += 2 {
		if i+1 < len(kv) {
			k, ok := kv[i].(string)
			if !ok {
				k = fmt.Sprintf("key_%d", i)
			}
			entry[k] = kv[i+1]
		}
	}

	// Marshal to compact JSON for readability in CI/log collectors
	b, _ := json.Marshal(entry)
	l.out.Println(string(b))
}

// Debug logs a debug-level event.
func (l *Logger) Debug(msg string, kv ...interface{}) {
	if l.level <= levelDebug {
		kv = append([]interface{}{"msg", msg}, kv...)
		l.logWithLevel("debug", kv...)
	}
}

// Info logs an info-level event.
func (l *Logger) Info(msg string, kv ...interface{}) {
	if l.level <= levelInfo {
		kv = append([]interface{}{"msg", msg}, kv...)
		l.logWithLevel("info", kv...)
	}
}

// Warn logs a warn-level event.
func (l *Logger) Warn(msg string, kv ...interface{}) {
	if l.level <= levelWarn {
		kv = append([]interface{}{"msg", msg}, kv...)
		l.logWithLevel("warn", kv...)
	}
}

// Error logs an error-level event.
func (l *Logger) Error(msg string, kv ...interface{}) {
	if l.level <= levelError {
		kv = append([]interface{}{"msg", msg}, kv...)
		l.logWithLevel("error", kv...)
	}
}