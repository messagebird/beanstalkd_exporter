package main

import (
	"fmt"
	"log/slog"
	"os"
)

// logger is a tiny wrapper around log/slog that keeps the call style of the
// removed github.com/prometheus/common/log package.
type logger struct {
	l     *slog.Logger
	level *slog.LevelVar
}

var log = newLogger()

func newLogger() *logger {
	lv := &slog.LevelVar{}
	lv.Set(slog.LevelWarn)
	return &logger{
		l:     slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: lv})),
		level: lv,
	}
}

// SetLevel sets the minimum level. Accepted values: debug, info, warn(ing), error.
func (l *logger) SetLevel(level string) error {
	var lv slog.Level
	switch level {
	case "warning":
		level = "warn"
		fallthrough
	default:
		if err := lv.UnmarshalText([]byte(level)); err != nil {
			return fmt.Errorf("invalid log level %q", level)
		}
	}
	l.level.Set(lv)
	return nil
}

func (l *logger) Debugf(format string, args ...interface{}) {
	l.l.Debug(fmt.Sprintf(format, args...))
}

func (l *logger) Warn(args ...interface{}) {
	l.l.Warn(fmt.Sprint(args...))
}

func (l *logger) Warnf(format string, args ...interface{}) {
	l.l.Warn(fmt.Sprintf(format, args...))
}

func (l *logger) Errorf(format string, args ...interface{}) {
	l.l.Error(fmt.Sprintf(format, args...))
}

func (l *logger) Errorln(args ...interface{}) {
	l.l.Error(fmt.Sprintln(args...))
}

func (l *logger) Fatal(args ...interface{}) {
	l.l.Error(fmt.Sprint(args...))
	os.Exit(1)
}
