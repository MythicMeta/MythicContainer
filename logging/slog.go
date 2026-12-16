package logging

import (
	"context"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/rs/zerolog"
)

// Options for configuring [SlogHandler]
type SlogHandlerOpts struct {
	// Set the maximum log level for filtering log records
	Level slog.Leveler

	// Omit prepending the "func" and "line" attributes from each record.
	OmitSource bool
}

// Logging handler compatible with [slog.Handler].
type SlogHandler struct {
	parent slog.Handler
	opts   SlogHandlerOpts
}

// Creates a new [SlogHandler] using the specified [SlogHandlerOpts]. Uses the default
// options if nil. For writing colorized log entries to stdout, see [NewStdoutConsoleWriter].
func NewSlogHandler(w io.Writer, opts *SlogHandlerOpts) *SlogHandler {
	if opts == nil {
		opts = &SlogHandlerOpts{}
	}

	return &SlogHandler{
		parent: zerolog.NewSlogHandler(zerolog.New(w).
			Level(convertSlogLevel(opts.Level.Level())).
			With().Timestamp().
			Logger()),
		opts: *opts,
	}
}

// Reports if the handler is enabled at the specified level.
func (s SlogHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return s.parent.Enabled(ctx, level)
}

func (s SlogHandler) Handle(ctx context.Context, r slog.Record) error {
	// Bail out early if not enabled for the record log level
	if !s.Enabled(ctx, r.Level) {
		return nil
	}

	// Attach source information.
	// To ensure validity with the previous logging implementation, prepend the
	// source attributes and split them up into separate `func` and `line` attributes.
	if !s.opts.OmitSource {
		if src := r.Source(); src != nil {
			newRecord := slog.NewRecord(r.Time, r.Level, r.Message, r.PC)
			newRecord.AddAttrs(slog.String("func", src.Function), slog.Int("line", src.Line))
			r.Attrs(func(a slog.Attr) bool {
				newRecord.AddAttrs(a)
				return true
			})
			r = newRecord
		}
	}

	return s.parent.Handle(ctx, r)
}

func (s SlogHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return s.parent.WithAttrs(attrs)
}

func (s SlogHandler) WithGroup(name string) slog.Handler {
	return s.parent.WithGroup(name)
}

// Creates a new [io.Writer] for [NewSlogHandler] that writes colorized log entries to stdout.
func NewStdoutConsoleWriter() io.Writer {
	return zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
}

// Convert a [slog.Level] to a [zerolog.Level]. Matches [slog.Level] conversion specifics
// for converting [LevelTrace] into [zerolog.TraceLevel]
func convertSlogLevel(level slog.Level) zerolog.Level {
	if level < slog.LevelDebug {
		return zerolog.TraceLevel
	} else if level < slog.LevelInfo {
		return zerolog.DebugLevel
	} else if level < slog.LevelWarn {
		return zerolog.InfoLevel
	} else if level < slog.LevelError {
		return zerolog.WarnLevel
	} else {
		return zerolog.ErrorLevel
	}
}

// Ensure [SlogHandler] is valid for [slog.Handler] interface
var _ slog.Handler = SlogHandler{}
