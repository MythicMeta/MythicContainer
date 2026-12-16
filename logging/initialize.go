package logging

import (
	"context"
	"log/slog"
	"os"
	"runtime"
	"time"

	"github.com/MythicMeta/MythicContainer/config"
)

// [slog.Level] level for logging trace records.
const LevelTrace slog.Level = -8

// Initializes and sets global application logging using the environment supplied
// "DEBUG_LEVEL" value.
func init() {
	level := slog.LevelInfo
	switch config.MythicConfig.DebugLevel {
	case "warning":
		level = slog.LevelWarn
	case "debug":
		level = slog.LevelDebug
	case "trace":
		level = LevelTrace
	}

	slog.SetDefault(
		slog.New(
			NewSlogHandler(NewStdoutConsoleWriter(), &SlogHandlerOpts{
				Level: level,
			}),
		))
}

func logInternal(level slog.Level, runtimeCaller int, message string, args ...any) {
	logger := slog.Default()
	if !logger.Enabled(context.Background(), level) {
		return
	}
	pc, _, _, _ := runtime.Caller(1 + runtimeCaller)
	r := slog.NewRecord(time.Now(), level, message, pc)
	r.Add(args...)
	_ = logger.Handler().Handle(context.Background(), r)
}

func prependError(err error, args ...any) []any {
	if err != nil {
		return append([]any{"error", err}, args...)
	}
	return args
}

func LogFatalError(err error, message string, messages ...interface{}) {
	logInternal(slog.LevelError, 1, message, prependError(err, messages...)...)
	os.Exit(1)
}

func LogTrace(message string, messages ...interface{}) {
	logInternal(LevelTrace, 1, message, messages...)
}

func LogDebug(message string, messages ...interface{}) {
	logInternal(slog.LevelDebug, 1, message, messages...)
}

func LogInfo(message string, messages ...interface{}) {
	logInternal(slog.LevelInfo, 1, message, messages...)
}

func LogWarning(message string, messages ...interface{}) {
	logInternal(slog.LevelWarn, 1, message, messages...)
}

func LogError(err error, message string, messages ...interface{}) {
	logInternal(slog.LevelError, 1, message, prependError(err, messages...)...)
}
