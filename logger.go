// Package logs предоставляет удобный интерфейс для структурированного логирования
// на основе стандартного пакета log/slog.
package logs

import (
	"context"
	"log/slog"
	"os"
)

// Переменная для подмены os.Exit в тестах
var osExit = os.Exit

// Logger представляет собой обертку над slog.Logger с расширенной функциональностью
// для структурированного логирования.
type Logger struct {
	*slog.Logger
}

// NewLogger создает новый экземпляр логгера с JSON форматированием.
// Принимает параметры конфигурации через opts.
func NewLogger(opts *Options) *Logger {
	if opts == nil || opts.HandlerOptions == nil {
		opts = &Options{
			HandlerOptions: &slog.HandlerOptions{},
		}
	}
	return &Logger{
		Logger: slog.New(slog.NewJSONHandler(os.Stdout, opts.HandlerOptions)),
	}
}

// NewPrettyLogger создает новый экземпляр логгера с человекочитаемым форматированием.
// Принимает параметры конфигурации через opts.
func NewPrettyLogger(opts *Options) *Logger {
	return &Logger{
		Logger: slog.New(NewPrettyHandler(os.Stdout, opts)),
	}
}

// NewDiscardLogger создает новый экземпляр логгера, который отбрасывает все сообщения.
// Полезно для тестирования или когда логирование нужно временно отключить.
func NewDiscardLogger() *Logger {
	return &Logger{
		Logger: slog.New(NewDiscardHandler()),
	}
}

// logAndCapture внутренний метод для логирования сообщений с захватом контекста.
func (l *Logger) logAndCapture(ctx context.Context, level slog.Level, msg string, args ...any) {
	l.Log(ctx, level, msg, args...)
}

// clone создает копию логгера для безопасного добавления атрибутов.
func (l *Logger) clone() *Logger {
	clonedLogger := &Logger{
		Logger: l.Logger,
	}
	return clonedLogger
}

// Info логирует информационное сообщение с указанным контекстом и дополнительными аргументами.
func (l *Logger) Info(ctx context.Context, msg string, args ...any) {
	l.logAndCapture(ctx, slog.LevelInfo, msg, args...)
}

// Warn логирует предупреждающее сообщение с указанным контекстом и дополнительными аргументами.
func (l *Logger) Warn(ctx context.Context, msg string, args ...any) {
	l.logAndCapture(ctx, slog.LevelWarn, msg, args...)
}

// Error логирует сообщение об ошибке с указанным контекстом и дополнительными аргументами.
func (l *Logger) Error(ctx context.Context, msg string, args ...any) {
	l.logAndCapture(ctx, slog.LevelError, msg, args...)
}

// Debug логирует отладочное сообщение с указанным контекстом и дополнительными аргументами.
func (l *Logger) Debug(ctx context.Context, msg string, args ...any) {
	l.Log(ctx, slog.LevelDebug, msg, args...)
}

// Fatal логирует критическую ошибку и завершает программу с кодом 1.
func (l *Logger) Fatal(ctx context.Context, msg string, args ...any) {
	l.logAndCapture(ctx, slog.LevelError, msg, args...)
	osExit(1)
}

// Trace логирует трассировочное сообщение с указанным контекстом и дополнительными аргументами.
func (l *Logger) Trace(ctx context.Context, msg string, args ...any) {
	l.Log(ctx, LevelTrace, msg, args...)
}

// Panic логирует сообщение об ошибке и вызывает панику с этим сообщением.
func (l *Logger) Panic(ctx context.Context, msg string, args ...any) {
	l.logAndCapture(ctx, slog.LevelError, msg, args...)
	panic(msg)
}

// With создает новый логгер с дополнительными атрибутами.
// Атрибуты добавляются ко всем последующим сообщениям логгера.
func (l *Logger) With(attrs ...any) *Logger {
	c := l.clone()
	return &Logger{Logger: c.Logger.With(attrs...)}
}
