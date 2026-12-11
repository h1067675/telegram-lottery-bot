# 🚀 STAGE 7 — Деплой и полировка

> ⚠️ **Этот документ самодостаточен.** Требует Stage 1-6.

## 🎯 Цель этапа
Задеплоить бэкенд на VPS, настроить CI/CD, добавить rate-limiting,
написать тесты, провести E2E-проверку по сквозному сценарию.

## ✅ Definition of Done
- [ ] Бэкенд работает на VPS (systemd + binary или Docker).
- [ ] Mini App задеплоен на GitHub Pages и доступен по HTTPS.
- [ ] BotFather настроен: Mini App URL указан.
- [ ] Rate-limiting на `/api/spin` (1 запрос/сек на пользователя).
- [ ] Rate-limiting на создание лотерей (дополнительная защита поверх лимита 3/день).
- [ ] Unit-тесты покрывают ≥ 70% сервисного слоя.
- [ ] Интеграционный тест на сквозной сценарий.
- [ ] README обновлён с инструкциями по деплою.
- [ ] E2E-сценарий из MASTER_PLAN.md пройден вручную.

## 📦 Артефакты
~~~
.github/workflows/
├── deploy-pages.yml      # уже есть из Stage 4
├── ci.yml                # тесты + линтеры
└── deploy-backend.yml    # опционально: деплой бэкенда
Dockerfile                # multi-stage build для Go
docker-compose.prod.yml   # для VPS
internal/delivery/http/middleware/ratelimit.go
tests/e2e/lottery_flow_test.go
~~~

## 🔧 Технические детали

### 1. `Dockerfile`
~~~dockerfile
# Build stage
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /bot cmd/bot/main.go

# Runtime stage
FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app
COPY --from=builder /bot .
COPY migrations ./migrations
EXPOSE 8080
CMD ["./bot"]
~~~

### 2. `docker-compose.prod.yml`
~~~yaml
version: "3.9"
services:
  bot:
    build: .
    env_file: .env
    ports: ["8080:8080"]
    depends_on:
      postgres: { condition: service_healthy }
      redis: { condition: service_healthy }
    restart: unless-stopped

  postgres:
    image: postgres:15-alpine
    env_file: .env
    volumes: ["pgdata:/var/lib/postgresql/data"]
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${DB_USER}"]
      interval: 5s

  redis:
    image: redis:7-alpine
    command: redis-server --requirepass ${REDIS_PASSWORD}
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s

volumes:
  pgdata:
~~~

### 3. `systemd` unit (альтернатива Docker)
~~~ini
# /etc/systemd/system/lottery-bot.service
[Unit]
Description=Lottery Telegram Bot
After=network.target postgresql.service redis.service

[Service]
Type=simple
User=lottery
WorkingDirectory=/opt/lottery-bot
ExecStart=/opt/lottery-bot/bot
Restart=always
EnvironmentFile=/opt/lottery-bot/.env

[Install]
WantedBy=multi-user.target
~~~

### 4. Rate-limiting middleware
~~~go
// На базе go-redis/redis_rate или собственного решения
func RateLimit(rdb *redis.Client, limit int, window time.Duration) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            userID := getUserIDFromContext(r.Context())
            key := fmt.Sprintf("ratelimit:%s:%s", r.URL.Path, userID)
            allowed, _ := redis_rate.Limit(r.Context(), rdb, key, limit, window)
            if !allowed {
                http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}

// Применение:
router.With(RateLimit(rdb, 1, time.Second)).Post("/api/spin", spinHandler.Spin)
~~~

### 5. `.github/workflows/ci.yml`
~~~yaml
name: CI
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgres:15
        env:
          POSTGRES_USER: test
          POSTGRES_PASSWORD: test
          POSTGRES_DB: test
        ports: ["5432:5432"]
      redis:
        image: redis:7
        ports: ["6379:6379"]
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: '1.22' }
      - run: go test ./... -coverprofile=coverage.out
      - run: go vet ./...
~~~

### 6. E2E-тест (скелет)
~~~go
// tests/e2e/lottery_flow_test.go
func TestFullLotteryFlow(t *testing.T) {
    // 1. Создать пользователя-дарителя
    // 2. Создать лотерею (6 секторов, 2 подарка, 3 попытки)
    // 3. Создать пользователя-получателя
    // 4. Принять лотерею
    // 5. Сделать 3 спина (1 free_spin)
    // 6. Проверить spins_left = 0
    // 7. Даритель запрашивает исполнение
    // 8. Получатель подтверждает
    // 9. Проверить status = completed
}
~~~

## 🧪 E2E-проверка (ручная)
Пройти сценарий из `MASTER_PLAN.md`:
1. ✅ User A создаёт лотерею.
2. ✅ Отправляет deep-link User B.
3. ✅ User B принимает.
4. ✅ User B крутит 3 раза.
5. ✅ User A видит подарки → жмёт «Исполнить».
6. ✅ User B подтверждает.
7. ✅ Через 24ч другой подарок автоподтверждается.
8. ✅ User A получает финальное уведомление.
9. ✅ Лотерея → `completed`.

## 🎯 Итог
После Stage 7 проект полностью готов к продакшену.
Все модули реализованы изолированно, каждый можно было разрабатывать
не трогая другие файлы (кроме `main.go` для регистрации новых модулей).

## 🏁 Проект завершён! 🎉