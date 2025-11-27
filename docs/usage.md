# Подробная документация по использованию logs

## Основные компоненты

### Logger
Основной тип `Logger` является оберткой над `slog.Logger` и предоставляет следующие возможности:

#### Конструкторы
- `NewLogger(opts *Options)` - создает новый логгер с JSON форматированием
- `NewPrettyLogger(opts *Options)` - создает логгер с человекочитаемым форматированием
- `NewDiscardLogger()` - создает логгер, который отбрасывает все сообщения

#### Методы логирования
- `Info(ctx context.Context, msg string, args ...any)` - логирование информационных сообщений
- `Warn(ctx context.Context, msg string, args ...any)` - логирование предупреждений
- `Error(ctx context.Context, msg string, args ...any)` - логирование ошибок
- `Debug(ctx context.Context, msg string, args ...any)` - логирование отладочной информации
- `Fatal(ctx context.Context, msg string, args ...any)` - логирование критических ошибок с завершением программы
- `Trace(ctx context.Context, msg string, args ...any)` - логирование трассировочной информации
- `Panic(ctx context.Context, msg string, args ...any)` - логирование с вызовом panic
- `With(attrs ...any)` - создание нового логгера с дополнительными атрибутами

### Поля (field.go)
Библиотека предоставляет набор вспомогательных функций для создания типизированных полей логов:

- `Any(key string, value any)` - поле произвольного типа
- `String(key, value string)` - строковое поле
- `Int64(key string, value int64)` - целочисленное поле (64 бит)
- `Int(key string, value int)` - целочисленное поле
- `Uint64(key string, value uint64)` - беззнаковое целочисленное поле (64 бит)
- `Float64(key string, value float64)` - поле с плавающей точкой
- `Bool(key string, value bool)` - логическое поле
- `Time(key string, value time.Time)` - временная метка
- `Duration(key string, value time.Duration)` - временной интервал
- `Err(val error)` - поле для ошибок

## Примеры использования

### 2. Использование PrettyLogger
PrettyLogger предоставляет человекочитаемый формат с цветовым оформлением для разных уровней логирования:

```go
package main

import (
    "context"
    "errors"
    "github.com/konstantinmerezhnikov/logs"
)

func main() {
    prettyLogger := logs.NewPrettyLogger(&logs.Options{})
    ctx := context.Background()
    
    // Логирование разных уровней
    prettyLogger.Debug(ctx, "Debug message", logs.String("component", "auth"))
    prettyLogger.Info(ctx, "Server started", logs.Int("port", 8080))
    prettyLogger.Warn(ctx, "High memory usage", logs.Float64("memory_gb", 14.7))
    prettyLogger.Error(ctx, "Database connection failed", 
        logs.String("db", "postgres"),
        logs.Err(errors.New("connection timeout")),
    )
}
```

### 3. Работа с атрибутами
Добавление постоянных атрибутов к логгеру:

```go
package main

import (
    "context"
    "time"
    "github.com/konstantinmerezhnikov/logs"
)

func main() {
    prettyLogger := logs.NewPrettyLogger(&logs.Options{})
    ctx := context.Background()
    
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
}
```

### 4. Группировка атрибутов
Организация атрибутов в логические группы:

```go
package main

import (
    "context"
    "github.com/konstantinmerezhnikov/logs"
)

func main() {
    prettyLogger := logs.NewPrettyLogger(&logs.Options{})
    ctx := context.Background()
    
    httpLogger := prettyLogger.With(
        logs.String("component", "http"),
    ).WithGroup("request")

    httpLogger.Info(ctx, "Incoming request",
        logs.String("method", "GET"),
        logs.String("path", "/api/v1/products"),
        logs.String("client_ip", "192.168.1.1"),
    )
}
```

### 5. Отключение логирования
Использование DiscardLogger для отключения вывода логов:

```go
package main

import (
    "context"
    "github.com/konstantinmerezhnikov/logs"
)

func main() {
    discardLogger := logs.NewDiscardLogger()
    ctx := context.Background()
    
    // Эти сообщения не будут выведены
    discardLogger.Info(ctx, "This message will be discarded")
    discardLogger.Error(ctx, "This error will be discarded")
}
```

### 6. Типы атрибутов
Примеры использования различных типов атрибутов:

```go
package main

import (
    "context"
    "time"
    "github.com/konstantinmerezhnikov/logs"
)

func main() {
    prettyLogger := logs.NewPrettyLogger(&logs.Options{})
    ctx := context.Background()
    
    prettyLogger.Info(ctx, "User activity",
        logs.Bool("is_admin", true),
        logs.Time("last_login", time.Now()),
        logs.Duration("session_duration", 30*time.Minute),
        logs.Int64("user_id", 123456789),
        logs.Uint64("file_size", 1024*1024),
        logs.Any("metadata", map[string]interface{}{
            "tags": []string{"important", "urgent"},
            "priority": 1,
        }),
    )
}
```

### 7. Трейсинг и обработка ошибок
Добавление информации о трейсинге и логирование ошибок:

```go
package main

import (
    "context"
    "errors"
    "github.com/konstantinmerezhnikov/logs"
)

func main() {
    prettyLogger := logs.NewPrettyLogger(&logs.Options{})
    ctx := context.Background()
    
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
```

### Рекомендации по использованию

1. **Уровни логирования**
   - `Debug` - для отладочной информации
   - `Info` - для информационных сообщений
   - `Warn` - для предупреждений
   - `Error` - для ошибок
   - `Fatal` - для критических ошибок (завершает программу)
   - `Panic` - для критических ошибок (вызывает panic)
   - `Trace` - для детальной трассировки

2. **Структурированное логирование**
   - Используйте типизированные атрибуты вместо форматированных строк
   - Группируйте связанные атрибуты с помощью WithGroup
   - Добавляйте контекстную информацию через With

3. **Производительность**
   - DiscardLogger для отключения логирования в тестах
   - PrettyLogger для разработки
   - JSONLogger для production

4. **Обработка ошибок**
   - Всегда используйте logs.Err для логирования ошибок
   - Добавляйте контекстную информацию к ошибкам
   - Используйте соответствующий уровень логирования 