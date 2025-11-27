// Package logs предоставляет удобный интерфейс для структурированного логирования.
package logs

import (
	"log/slog"
	"time"
)

// Any создает атрибут логгера с произвольным значением.
// Принимает ключ и значение любого типа.
func Any(key string, value any) slog.Attr { return slog.Any(key, value) }

// String создает атрибут логгера со строковым значением.
// Принимает ключ и строковое значение.
func String(key, value string) slog.Attr { return slog.String(key, value) }

// Int64 создает атрибут логгера с 64-битным целочисленным значением.
// Принимает ключ и целочисленное значение типа int64.
func Int64(key string, value int64) slog.Attr { return slog.Int64(key, value) }

// Int создает атрибут логгера с целочисленным значением.
// Принимает ключ и целочисленное значение типа int.
func Int(key string, value int) slog.Attr { return slog.Int(key, value) }

// Uint64 создает атрибут логгера с беззнаковым 64-битным целочисленным значением.
// Принимает ключ и беззнаковое целочисленное значение типа uint64.
func Uint64(key string, value uint64) slog.Attr { return slog.Uint64(key, value) }

// Float64 создает атрибут логгера с 64-битным значением с плавающей точкой.
// Принимает ключ и значение с плавающей точкой типа float64.
func Float64(key string, value float64) slog.Attr { return slog.Float64(key, value) }

// Bool создает атрибут логгера с логическим значением.
// Принимает ключ и логическое значение.
func Bool(key string, value bool) slog.Attr { return slog.Bool(key, value) }

// Time создает атрибут логгера с временной меткой.
// Принимает ключ и значение времени типа time.Time.
func Time(key string, value time.Time) slog.Attr { return slog.Time(key, value) }

// Duration создает атрибут логгера с временным интервалом.
// Принимает ключ и значение длительности типа time.Duration.
func Duration(key string, value time.Duration) slog.Attr { return slog.Duration(key, value) }

// Err создает атрибут логгера с ошибкой.
// Принимает значение ошибки и создает атрибут с ключом "error" и текстом ошибки.
func Err(val error) slog.Attr { return Any("error", val.Error()) }
