package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
	"runtime"
	"strings"
	"time"
	"path/filepath"
)

var log *slog.Logger

// This function intializes the logger and the log file
func Init(path string, level string) (io.Closer, error) {
	// First Open the file and Create if not There

	dir := filepath.Dir(path)
	if dir != "." && dir != ""{
		if err := os.MkdirAll(dir, 0755); err != nil{
			return nil, err
		}
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}
	// Then add the handler attributes
	opts := &slog.HandlerOptions{
		Level:     parseLevel(level),
		AddSource: true,
	}

	// Then Setting Log to a Value
	log = slog.New(slog.NewJSONHandler(file, opts))

	return file, nil
}

// This function verifies the level from the string
func parseLevel(level string) slog.Level {
	switch strings.ToLower(level) {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	case "info":
		return slog.LevelInfo
	default:
		return slog.LevelInfo
	}
}

// Now this function is a general one for writing the logs and args properly
func write(ctx context.Context, level slog.Level, msg string, args map[string]any) {

	// Checking the log object first
	if log == nil {
		return
	}

	if !log.Enabled(ctx, level) {
		return
	}

	var pcs [1]uintptr
	runtime.Callers(3, pcs[:])

	r := slog.NewRecord(time.Now(), level, msg, pcs[0])

	for k, v := range(args){
		r.AddAttrs(slog.Any(k, v))
	}
	_ = log.Handler().Handle(ctx, r)
}

// Creating the Debug Functions
func Debug(msg string, args map[string]any) { write(context.Background(), slog.LevelDebug, msg, args) }
func Info(msg string, args map[string]any)  { write(context.Background(), slog.LevelInfo, msg, args) }
func Warn(msg string, args map[string]any)  { write(context.Background(), slog.LevelWarn, msg, args) }
func Error(msg string, args map[string]any) { write(context.Background(), slog.LevelError, msg, args) }
