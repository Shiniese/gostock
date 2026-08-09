package cmd

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"time"
)

var logger *slog.Logger

func init() {
	logger = newLogger(slog.LevelInfo)
}

func newLogger(level slog.Level) *slog.Logger {
	return slog.New(&cliHandler{
		w:     os.Stderr,
		level: level,
	})
}

type cliHandler struct {
	w     io.Writer
	level slog.Leveler
}

func (h *cliHandler) Enabled(_ context.Context, l slog.Level) bool {
	return l >= h.level.Level()
}

func (h *cliHandler) Handle(_ context.Context, r slog.Record) error {
	ts := r.Time.Format("2006-01-02 15:04:05")
	prefix := ""
	switch {
	case r.Level >= slog.LevelError:
		prefix = "✘ "
	case r.Level >= slog.LevelWarn:
		prefix = "⚠ "
	case r.Level >= slog.LevelDebug:
		prefix = "… "
	default:
		if strings.HasPrefix(r.Message, "✔") {
			prefix = ""
		}
	}
	_, err := fmt.Fprintf(h.w, "[%s] %s%s\n", ts, prefix, r.Message)
	return err
}

func (h *cliHandler) WithAttrs(attrs []slog.Attr) slog.Handler { return h }
func (h *cliHandler) WithGroup(name string) slog.Handler       { return h }

func setVerbose() {
	logger = newLogger(slog.LevelDebug)
}

func setQuiet() {
	logger = newLogger(slog.LevelError)
}

func logf(format string, args ...interface{}) {
	logger.Info(fmt.Sprintf(format, args...))
}

func logOK(format string, args ...interface{}) {
	logger.Info("✔ " + fmt.Sprintf(format, args...))
}

func logFail(format string, args ...interface{}) {
	logger.Error(fmt.Sprintf(format, args...))
}

func logDebug(format string, args ...interface{}) {
	logger.Debug(fmt.Sprintf(format, args...))
}

func elapsed(start time.Time) string {
	return time.Since(start).Round(time.Millisecond).String()
}
