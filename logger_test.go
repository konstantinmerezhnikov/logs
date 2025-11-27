package logs

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestLogger_NewLogger(t *testing.T) {
	tests := []struct {
		name string
		opts *Options
	}{
		{
			name: "nil options",
			opts: nil,
		},
		{
			name: "nil handler options",
			opts: &Options{},
		},
		{
			name: "with options",
			opts: &Options{
				HandlerOptions: &slog.HandlerOptions{
					Level: slog.LevelDebug,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := NewLogger(tt.opts)
			if logger == nil {
				t.Error("NewLogger() returned nil")
				return
			}

			// Проверяем, что логгер имеет корректные опции
			if logger.Logger == nil {
				t.Error("logger.Logger is nil")
				return
			}

			// Проверяем, что логирование работает
			output := &strings.Builder{}
			testLogger := &Logger{
				Logger: slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{})),
			}

			ctx := context.Background()
			testLogger.Info(ctx, "test message")

			if output.Len() == 0 {
				t.Error("logger output is empty")
			}

			var got map[string]interface{}
			if err := json.Unmarshal([]byte(output.String()), &got); err != nil {
				t.Fatalf("failed to unmarshal log output: %v", err)
			}

			if got["msg"] != "test message" {
				t.Errorf("wrong message: got %v want 'test message'", got["msg"])
			}
		})
	}
}

func TestLogger_Levels(t *testing.T) {
	ctx := context.Background()
	output := &strings.Builder{}

	opts := &Options{
		HandlerOptions: &slog.HandlerOptions{
			Level: LevelTrace,
		},
	}

	logger := &Logger{
		Logger: slog.New(slog.NewJSONHandler(output, opts.HandlerOptions)),
	}

	tests := []struct {
		name     string
		logFunc  func()
		wantLvl  slog.Level
		wantMsg  string
		wantAttr string
	}{
		{
			name: "debug level",
			logFunc: func() {
				logger.Debug(ctx, "debug msg", String("key", "value"))
			},
			wantLvl:  slog.LevelDebug,
			wantMsg:  "debug msg",
			wantAttr: "value",
		},
		{
			name: "info level",
			logFunc: func() {
				logger.Info(ctx, "info msg", String("key", "value"))
			},
			wantLvl:  slog.LevelInfo,
			wantMsg:  "info msg",
			wantAttr: "value",
		},
		{
			name: "warn level",
			logFunc: func() {
				logger.Warn(ctx, "warn msg", String("key", "value"))
			},
			wantLvl:  slog.LevelWarn,
			wantMsg:  "warn msg",
			wantAttr: "value",
		},
		{
			name: "error level",
			logFunc: func() {
				logger.Error(ctx, "error msg", String("key", "value"))
			},
			wantLvl:  slog.LevelError,
			wantMsg:  "error msg",
			wantAttr: "value",
		},
		{
			name: "trace level",
			logFunc: func() {
				logger.Trace(ctx, "trace msg", String("key", "value"))
			},
			wantLvl:  LevelTrace,
			wantMsg:  "trace msg",
			wantAttr: "value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output.Reset()
			tt.logFunc()

			var got map[string]interface{}
			if err := json.Unmarshal([]byte(output.String()), &got); err != nil {
				t.Fatalf("failed to unmarshal log output: %v", err)
			}

			gotLevel := got["level"].(string)
			if tt.wantLvl == LevelTrace {
				if gotLevel != "DEBUG-4" {
					t.Errorf("wrong level: got %v want DEBUG-4", gotLevel)
				}
			} else {
				if gotLevel != tt.wantLvl.String() {
					t.Errorf("wrong level: got %v want %v", gotLevel, tt.wantLvl)
				}
			}

			if got["msg"] != tt.wantMsg {
				t.Errorf("wrong message: got %v want %v", got["msg"], tt.wantMsg)
			}
			if got["key"] != tt.wantAttr {
				t.Errorf("wrong attribute: got %v want %v", got["key"], tt.wantAttr)
			}
		})
	}
}

func TestLogger_With(t *testing.T) {
	output := &strings.Builder{}
	ctx := context.Background()

	logger := &Logger{
		Logger: slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{})),
	}

	withLogger := logger.With(
		String("service", "test"),
		Int("version", 1),
	)

	withLogger.Info(ctx, "test message")

	var got map[string]interface{}
	if err := json.Unmarshal([]byte(output.String()), &got); err != nil {
		t.Fatalf("failed to unmarshal log output: %v", err)
	}

	if got["service"] != "test" {
		t.Errorf("wrong service: got %v want test", got["service"])
	}
	if got["version"].(float64) != 1 {
		t.Errorf("wrong version: got %v want 1", got["version"])
	}
}

func TestLogger_WithGroup(t *testing.T) {
	output := &strings.Builder{}

	logger := &Logger{
		Logger: slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{})),
	}

	groupLogger := logger.With(
		String("service", "test"),
	).WithGroup("request")

	groupLogger.Info("test message",
		String("method", "GET"),
		String("path", "/api"),
	)

	var got map[string]interface{}
	if err := json.Unmarshal([]byte(output.String()), &got); err != nil {
		t.Fatalf("failed to unmarshal log output: %v", err)
	}

	request, ok := got["request"].(map[string]interface{})
	if !ok {
		t.Fatal("request group not found in output")
	}

	if request["method"] != "GET" {
		t.Errorf("wrong method: got %v want GET", request["method"])
	}
	if request["path"] != "/api" {
		t.Errorf("wrong path: got %v want /api", request["path"])
	}

	if got["service"] != "test" {
		t.Errorf("wrong service: got %v want test", got["service"])
	}
}

func TestLogger_Fields(t *testing.T) {
	output := &strings.Builder{}
	ctx := context.Background()

	logger := &Logger{
		Logger: slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{})),
	}

	testTime := time.Now()
	testDuration := 5 * time.Second
	testError := errors.New("test error")

	tests := []struct {
		name     string
		field    slog.Attr
		wantKey  string
		wantType string
	}{
		{
			name:     "string field",
			field:    String("str", "value"),
			wantKey:  "str",
			wantType: "string",
		},
		{
			name:     "int field",
			field:    Int("int", 42),
			wantKey:  "int",
			wantType: "number",
		},
		{
			name:     "int64 field",
			field:    Int64("int64", 42),
			wantKey:  "int64",
			wantType: "number",
		},
		{
			name:     "uint64 field",
			field:    Uint64("uint64", 42),
			wantKey:  "uint64",
			wantType: "number",
		},
		{
			name:     "float64 field",
			field:    Float64("float64", 3.14),
			wantKey:  "float64",
			wantType: "number",
		},
		{
			name:     "bool field",
			field:    Bool("bool", true),
			wantKey:  "bool",
			wantType: "boolean",
		},
		{
			name:     "time field",
			field:    Time("time", testTime),
			wantKey:  "time",
			wantType: "string",
		},
		{
			name:     "duration field",
			field:    Duration("duration", testDuration),
			wantKey:  "duration",
			wantType: "number",
		},
		{
			name:     "error field",
			field:    Err(testError),
			wantKey:  "error",
			wantType: "string",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output.Reset()
			logger.Info(ctx, "test", tt.field)

			var got map[string]interface{}
			if err := json.Unmarshal([]byte(output.String()), &got); err != nil {
				t.Fatalf("failed to unmarshal log output: %v", err)
			}

			if _, ok := got[tt.wantKey]; !ok {
				t.Errorf("field %s not found in output", tt.wantKey)
			}

			switch tt.wantType {
			case "string":
				if _, ok := got[tt.wantKey].(string); !ok {
					t.Errorf("field %s is not a string", tt.wantKey)
				}
			case "number":
				if _, ok := got[tt.wantKey].(float64); !ok {
					t.Errorf("field %s is not a number", tt.wantKey)
				}
			case "boolean":
				if _, ok := got[tt.wantKey].(bool); !ok {
					t.Errorf("field %s is not a boolean", tt.wantKey)
				}
			}
		})
	}
}

func TestLogger_DiscardHandler(t *testing.T) {
	logger := NewDiscardLogger()
	ctx := context.Background()

	// Проверяем, что все уровни логирования игнорируются
	logger.Debug(ctx, "should be discarded")
	logger.Info(ctx, "should be discarded")
	logger.Warn(ctx, "should be discarded")
	logger.Error(ctx, "should be discarded")
	logger.Trace(ctx, "should be discarded")

	// Проверяем, что With и WithGroup возвращают тот же discard handler
	withLogger := logger.With(String("key", "value"))
	if withLogger == nil {
		t.Error("With() returned nil")
	}

	// Проверяем, что методы WithAttrs и WithGroup не меняют поведение
	discardHandler := NewDiscardHandler()
	if discardHandler.Enabled(ctx, slog.LevelInfo) {
		t.Error("DiscardHandler.Enabled() should always return false")
	}

	withAttrs := discardHandler.WithAttrs([]slog.Attr{String("key", "value")})
	if withAttrs != discardHandler {
		t.Error("WithAttrs() should return the same handler")
	}

	withGroup := discardHandler.WithGroup("group")
	if withGroup != discardHandler {
		t.Error("WithGroup() should return the same handler")
	}
}

func TestLogger_PrettyHandler(t *testing.T) {
	output := &strings.Builder{}
	opts := &Options{
		HandlerOptions: &slog.HandlerOptions{
			Level: slog.LevelDebug,
		},
	}

	handler := NewPrettyHandler(output, opts)
	logger := &Logger{
		Logger: slog.New(handler),
	}

	ctx := context.Background()

	// Тестируем все уровни логирования
	logger.Debug(ctx, "debug message", String("test", "value"))
	logger.Info(ctx, "info message", String("test", "value"))
	logger.Warn(ctx, "warn message", String("test", "value"))
	logger.Error(ctx, "error message", String("test", "value"))

	result := output.String()

	// Проверяем форматирование времени
	if !strings.Contains(result, "[") || !strings.Contains(result, "]") {
		t.Error("PrettyHandler output doesn't contain formatted time")
	}

	// Проверяем различные уровни логирования
	levels := []string{"DEBUG", "INFO", "WARN", "ERROR"}
	for _, level := range levels {
		if !strings.Contains(result, level) {
			t.Errorf("PrettyHandler output doesn't contain level %s", level)
		}
	}

	// Проверяем наличие атрибутов
	if !strings.Contains(result, `"test": "value"`) {
		t.Error("PrettyHandler output doesn't contain attributes")
	}
}

func TestLogger_Fatal(t *testing.T) {
	output := &strings.Builder{}
	logger := &Logger{
		Logger: slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{})),
	}
	ctx := context.Background()

	// Создаем канал для отслеживания вызова os.Exit
	exitCalled := make(chan int, 1)
	originalOsExit := osExit
	defer func() { osExit = originalOsExit }()

	osExit = func(code int) {
		exitCalled <- code
		// Не вызываем реальный os.Exit
	}

	logger.Fatal(ctx, "fatal error")

	select {
	case code := <-exitCalled:
		if code != 1 {
			t.Errorf("Expected exit code 1, got %d", code)
		}
	case <-time.After(time.Second):
		t.Error("Fatal() did not call os.Exit")
	}

	var got map[string]interface{}
	if err := json.Unmarshal([]byte(output.String()), &got); err != nil {
		t.Fatalf("failed to unmarshal log output: %v", err)
	}

	if got["level"] != "ERROR" {
		t.Errorf("wrong level: got %v want ERROR", got["level"])
	}
	if got["msg"] != "fatal error" {
		t.Errorf("wrong message: got %v want 'fatal error'", got["msg"])
	}
}

func TestLogger_Panic(t *testing.T) {
	output := &strings.Builder{}
	logger := &Logger{
		Logger: slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{})),
	}
	ctx := context.Background()

	defer func() {
		if r := recover(); r == nil {
			t.Error("Panic() did not panic")
		}

		var got map[string]interface{}
		if err := json.Unmarshal([]byte(output.String()), &got); err != nil {
			t.Fatalf("failed to unmarshal log output: %v", err)
		}

		if got["level"] != "ERROR" {
			t.Errorf("wrong level: got %v want ERROR", got["level"])
		}
		if got["msg"] != "panic error" {
			t.Errorf("wrong message: got %v want 'panic error'", got["msg"])
		}
	}()

	logger.Panic(ctx, "panic error")
}
