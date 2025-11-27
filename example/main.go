package main

import (
	"context"
	"errors"
	"time"

	"github.com/konstantinmerezhnikov/logs"
)

func main() {
	// Пример 1: Базовое использование с JSON форматированием
	jsonLogger := logs.NewLogger(&logs.Options{})
	ctx := context.Background()

	jsonLogger.Info(ctx, "Starting application",
		logs.String("environment", "production"),
		logs.Int("port", 8080),
	)

	// Пример 2: Использование PrettyLogger с цветным форматированием
	prettyLogger := logs.NewPrettyLogger(&logs.Options{})

	// Логирование разных уровней
	prettyLogger.Debug(ctx, "Debug message", logs.String("component", "auth"))
	prettyLogger.Info(ctx, "Server started", logs.Int("port", 8080))
	prettyLogger.Warn(ctx, "High memory usage", logs.Float64("memory_gb", 14.7))
	prettyLogger.Error(ctx, "Database connection failed",
		logs.String("db", "postgres"),
		logs.Err(errors.New("connection timeout")),
	)

	// Пример 3: Использование дополнительных атрибутов
	loggerWithAttrs := prettyLogger.With(
		logs.String("service", "api"),
		logs.String("version", "1.0.0"),
	)

	loggerWithAttrs.Info(ctx, "Request processed",
		logs.String("method", "POST"),
		logs.String("path", "/api/v1/users"),
		logs.Int("status", 200),
		logs.Duration("duration", 127*time.Millisecond),
	)

	// Пример 4: Группировка атрибутов
	httpLogger := prettyLogger.With(
		logs.String("component", "http"),
	).WithGroup("request")

	httpLogger.Info("Incoming request",
		logs.String("method", "GET"),
		logs.String("path", "/api/v1/products"),
		logs.String("client_ip", "192.168.1.1"),
	)

	// Пример 5: Отключение логирования
	discardLogger := logs.NewDiscardLogger()
	// Эти сообщения не будут выведены
	discardLogger.Info(ctx, "This message will be discarded")
	discardLogger.Error(ctx, "This error will be discarded")

	// Пример 6: Использование различных типов атрибутов
	prettyLogger.Info(ctx, "User activity",
		logs.Bool("is_admin", true),
		logs.Time("last_login", time.Now()),
		logs.Duration("session_duration", 30*time.Minute),
		logs.Int64("user_id", 123456789),
		logs.Uint64("file_size", 1024*1024),
		logs.Any("metadata", map[string]interface{}{
			"tags":     []string{"important", "urgent"},
			"priority": 1,
		}),
	)

	// Пример 7: Обработка ошибок с трейсингом
	traceLogger := prettyLogger.With(
		logs.String("trace_id", "abc-123-xyz"),
		logs.String("span_id", "span-456"),
	)

	if err := someOperation(); err != nil {
		traceLogger.Error(ctx, "Operation failed",
			logs.Err(err),
			logs.String("operation", "data_processing"),
		)
	}
}

func someOperation() error {
	return errors.New("unexpected error occurred")
}
