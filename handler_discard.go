// Package logs предоставляет удобный интерфейс для структурированного логирования.
package logs

import (
	"context"
	"log/slog"
)

// discardHandler реализует интерфейс slog.Handler для отбрасывания всех сообщений логирования.
// Используется в случаях, когда необходимо отключить логирование.
type discardHandler struct{}

// NewDiscardHandler создает новый обработчик, который отбрасывает все сообщения логирования.
// Возвращает реализацию интерфейса slog.Handler.
func NewDiscardHandler() slog.Handler { return &discardHandler{} }

// Enabled всегда возвращает false, указывая что логирование отключено для всех уровней.
func (d *discardHandler) Enabled(context.Context, slog.Level) bool { return false }

// Handle реализует метод интерфейса slog.Handler, отбрасывая все записи логирования.
func (d *discardHandler) Handle(context.Context, slog.Record) error { return nil }

// WithAttrs реализует метод интерфейса slog.Handler, возвращая тот же обработчик без изменений.
func (d *discardHandler) WithAttrs([]slog.Attr) slog.Handler { return d }

// WithGroup реализует метод интерфейса slog.Handler, возвращая тот же обработчик без изменений.
func (d *discardHandler) WithGroup(string) slog.Handler { return d }
