# Logs

Библиотека для логирования данных на языке Go, построенная на основе стандартного пакета `log/slog`. Библиотека предоставляет удобный интерфейс для структурированного логирования с различными уровнями детализации и форматами вывода.

## Установка

Библиотека находится в приватном репозитории. Для установки необходимо:

1. Убедиться, что у вас есть доступ к репозиторию
2. Настроить аутентификацию через .netrc:
   ```bash
   # Создайте или отредактируйте файл ~/.netrc
   machine github.com
   login your-username
   password your-personal-access-token
   ```

3. Добавить приватный репозиторий в ваш проект:
   ```bash
   # Добавьте зависимость
   go get github.com/konstantinmerezhnikov/logs@latest
   
   # Обновите зависимости
   go mod tidy
   ```

Если у вас нет доступа к репозиторию или возникли проблемы с аутентификацией, обратитесь к администратору проекта.

### JSON логирование

```go
package main

import (
    "context"
    "github.com/konstantinmerezhnikov/logs"
)

func main() {
    // Создание логгера
    logger := logs.NewLogger(&logs.Options{})
    ctx := context.Background()

    // Простое логирование
    logger.Info(ctx, "Application started")

    // Логирование с атрибутами
    logger.Info(ctx, "Server configuration", 
        logs.String("env", "production"),
        logs.Int("port", 8080),
    )
}
```

### Человекочитаемый формат с цветами

```go
package main

import (
    "context"
    "github.com/konstantinmerezhnikov/logs"
)

func main() {
    // Создание логгера с человекочитаемым форматом
    logger := logs.NewPrettyLogger(&logs.Options{})
    ctx := context.Background()

    // Логирование разных уровней
    logger.Info(ctx, "Server started", logs.Int("port", 8080))
    logger.Warn(ctx, "High memory usage", logs.Float64("memory_gb", 14.7))
    logger.Error(ctx, "Connection failed", logs.String("service", "database"))
}
```

## Документация

Подробная документация доступна в директории [docs](docs/):
- [Полное руководство по использованию](docs/usage.md)

## Зависимости
- Go 1.21 или выше (использует `log/slog`)