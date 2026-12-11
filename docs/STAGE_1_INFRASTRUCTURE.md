# 🏗 STAGE 1 — Инфраструктура

> ⚠️ **Этот документ самодостаточен.** Для выполнения этапа не требуется чтение
> других планов. Все необходимые решения описаны ниже.

## 🎯 Цель этапа
Поднять фундамент проекта: контейнеры с Postgres и Redis, загрузку конфигов,
подключение к БД, систему миграций, логгер и точку входа `main.go`.
После этапа — `go run cmd/bot/main.go` стартует, подключается к БД/Redis,
применяет миграции и корректно завершается по SIGINT.

## ✅ Definition of Done
- [ ] `docker-compose up -d` поднимает Postgres 15 + Redis 7.
- [ ] `go run cmd/bot/main.go` стартует без ошибок.
- [ ] При старте применяются все миграции из `migrations/`.
- [ ] Конфиг читается из `.env` через viper, есть `.env.example`.
- [ ] Логгер (slog) пишет в stdout с уровнем из конфига.
- [ ] Graceful shutdown по SIGINT/SIGTERM закрывает БД, Redis, HTTP-сервер.
- [ ] Health-check эндпоинт `GET /healthz` возвращает 200.
- [ ] Makefile с командами: `make up`, `make down`, `make run`.
- [ ] README с инструкцией запуска.

## 📦 Артефакты (файлы)
~~~
lottery-bot/
├── cmd/bot/main.go
├── internal/
│   ├── config/config.go
│   ├── pkg/logger/logger.go
│   └── infrastructure/
│       ├── postgres/client.go
│       ├── redis/client.go
│       └── http/server.go
├── migrations/
│   ├── 000000_init_schema.up.sql
│   └── 000000_init_schema.down.sql
├── docker-compose.yml
├── Makefile
├── .env.example
├── .gitignore
├── go.mod
└── README.md
~~~

## 🔧 Технические детали

### 1. `docker-compose.yml`
~~~yaml
version: "3.9"
services:
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_USER: ${DB_USER}
      POSTGRES_PASSWORD: ${DB_PASSWORD}
      POSTGRES_DB: ${DB_NAME}
    ports: ["5432:5432"]
    volumes: ["pgdata:/var/lib/postgresql/data"]
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${DB_USER}"]
      interval: 5s
      retries: 5

  redis:
    image: redis:7-alpine
    ports: ["6379:6379"]
    command: redis-server --requirepass ${REDIS_PASSWORD}
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s

volumes:
  pgdata:
~~~

### 2. `.env.example`
~~~env
APP_ENV=dev
APP_PORT=8080
LOG_LEVEL=info

DB_HOST=localhost
DB_PORT=5432
DB_USER=lottery
DB_PASSWORD=lottery
DB_NAME=lottery
DB_SSLMODE=disable

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=redis

TELEGRAM_BOT_TOKEN=
TELEGRAM_BOT_USERNAME=

MINI_APP_URL=https://username.github.io/lottery-bot/
~~~

### 3. `internal/config/config.go`
* Структура `Config` с вложенными `App`, `DB`, `Redis`, `Telegram`, `MiniApp`.
* Загрузка через `viper`: `.env` → env vars → defaults.
* Валидация обязательных полей (`TELEGRAM_BOT_TOKEN`).
* Функция `Load() (*Config, error)`.

### 4. `internal/pkg/logger/logger.go`
* Обёртка над `log/slog` (стандартная библиотека, Go 1.21+).
* Инициализация с уровнем из конфига.
* JSON-формат в prod, text — в dev.

### 5. `internal/infrastructure/postgres/client.go`
* `pgxpool` (jackc/pgx/v5).
* Функция `New(cfg config.DB) (*pgxpool.Pool, error)`.
* Метод `RunMigrations(migrationsPath string) error` через `golang-migrate/migrate`.

### 6. `internal/infrastructure/redis/client.go`
* `go-redis/redis/v9`.
* Функция `New(cfg config.Redis) (*redis.Client, error)`.
* `Ping` при старте, `Close`.

### 7. `internal/infrastructure/http/server.go`
* `net/http` + `chi` роутер.
* `GET /healthz` → 200 `{"status":"ok"}`.
* Graceful shutdown с таймаутом 10с.

### 8. `cmd/bot/main.go`
~~~go
func main() {
    cfg := config.MustLoad()
    log := logger.New(cfg.LogLevel)

    db, err := postgres.New(cfg.DB)
    if err != nil { log.Fatal(err) }
    defer db.Close()

    if err := postgres.RunMigrations(db, "./migrations"); err != nil {
        log.Fatal(err)
    }

    rdb, err := redis.New(cfg.Redis)
    if err != nil { log.Fatal(err) }
    defer rdb.Close()

    srv := httpserver.New(cfg.App.Port)
    go srv.Start()

    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    srv.Shutdown(ctx)
    log.Info("shutdown complete")
}
~~~

### 9. `migrations/000000_init_schema.up.sql`
Пустая миграция-заглушка (схема будет добавлена в Stage 2):
~~~sql
-- placeholder: схема будет добавлена в Stage 2
SELECT 1;
~~~

### 10. `Makefile`
~~~makefile
.PHONY: up down run build

up:
    docker-compose up -d

down:
    docker-compose down

run:
    go run cmd/bot/main.go

build:
    go build -o bin/bot cmd/bot/main.go
~~~

### 11. `go.mod` — зависимости
~~~
github.com/spf13/viper
github.com/jackc/pgx/v5
github.com/golang-migrate/migrate/v4
github.com/go-redis/redis/v9
github.com/go-chi/chi/v5
~~~

## 🧪 Как тестировать
1. `cp .env.example .env` → заполнить `TELEGRAM_BOT_TOKEN`.
2. `make up` → `docker ps` показывает postgres и redis.
3. `make run` → в логах:
   ~~~
   INFO connected to postgres
   INFO migrations applied successfully
   INFO connected to redis
   INFO http server listening on :8080
   ~~~
4. `curl http://localhost:8080/healthz` → `{"status":"ok"}`.
5. `Ctrl+C` → в логах `shutdown complete`.
6. `make down` → контейнеры остановлены.

## 🚫 Что НЕ входит в этот этап
* ❌ Таблицы бизнес-сущностей (users, lotteries, и т.д.) — Stage 2+.
* ❌ Telegram-бот handler'ы — Stage 2.
* ❌ HTTP API для Mini App — Stage 4.
* ❌ Frontend Mini App — Stage 4.
* ❌ Бизнес-логика — Stage 2+.

## ➡️ Переход к следующему этапу
После выполнения DoD — открываем `STAGE_2_USER_MODULE.md`.
Все артефакты Stage 1 остаются неизменными и используются как база.