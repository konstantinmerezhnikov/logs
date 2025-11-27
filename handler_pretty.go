// Package logs предоставляет удобный интерфейс для структурированного логирования.
package logs

import (
	"context"
	"encoding/json"
	"io"
	stdLog "log"
	"log/slog"

	"github.com/fatih/color"
)

// PrettyHandler реализует форматированный вывод логов с цветовым оформлением.
// Предоставляет человекочитаемый формат вывода с поддержкой цветов для различных
// уровней логирования и структурированных данных в JSON формате.
type PrettyHandler struct {
	slog.Handler
	l     *stdLog.Logger
	attrs []slog.Attr
}

// NewPrettyHandler создает новый обработчик с форматированным выводом.
// Принимает io.Writer для вывода и параметры конфигурации.
// Возвращает настроенный обработчик с поддержкой цветного форматирования.
func NewPrettyHandler(out io.Writer, opts *Options) *PrettyHandler {
	h := &PrettyHandler{
		Handler: slog.NewJSONHandler(out, opts.HandlerOptions),
		l:       stdLog.New(out, "", 0),
	}

	return h
}

// Handle обрабатывает запись лога, форматируя её с цветовым оформлением.
// Метод форматирует временную метку, уровень логирования (с соответствующим цветом),
// сообщение и дополнительные поля в JSON формате.
func (h *PrettyHandler) Handle(_ context.Context, r slog.Record) error {
	level := r.Level.String() + ":"

	switch r.Level {
	case slog.LevelDebug:
		level = color.MagentaString(level)
	case slog.LevelInfo:
		level = color.BlueString(level)
	case slog.LevelWarn:
		level = color.YellowString(level)
	case slog.LevelError:
		level = color.RedString(level)
	case LevelFatal:
		level = color.HiRedString(level)
	case LevelPanic:
		level = color.HiMagentaString(level)
	}

	fields := make(map[string]interface{}, r.NumAttrs())

	r.Attrs(func(a slog.Attr) bool {
		fields[a.Key] = a.Value.Any()

		return true
	})

	for _, a := range h.attrs {
		fields[a.Key] = a.Value.Any()
	}

	var b []byte
	var err error

	if len(fields) > 0 {
		b, err = json.MarshalIndent(fields, "", "  ")
		if err != nil {
			return err
		}
	}

	timeStr := r.Time.Format("[15:05:05.000]")
	msg := color.CyanString(r.Message)

	h.l.Println(
		timeStr,
		level,
		msg,
		color.WhiteString(string(b)),
	)

	return nil
}

// WithAttrs создает новый обработчик с дополнительными атрибутами.
// Атрибуты будут добавлены ко всем последующим записям лога.
func (h *PrettyHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &PrettyHandler{
		Handler: h.Handler,
		l:       h.l,
		attrs:   attrs,
	}
}

// WithGroup создает новый обработчик с указанной группой атрибутов.
// Группа используется для организации атрибутов в иерархическую структуру.
func (h *PrettyHandler) WithGroup(name string) slog.Handler {
	return &PrettyHandler{
		Handler: h.Handler.WithGroup(name),
		l:       h.l,
	}
}
