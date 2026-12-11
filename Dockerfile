# Этап 1: Сборка
FROM golang:1.27-alpine AS builder

WORKDIR /app

# Копируем файлы зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем бинарник
RUN CGO_ENABLED=0 GOOS=linux go build -o /bot cmd/bot/main.go

# Этап 2: Минимальный runtime
FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Копируем бинарник и миграции
COPY --from=builder /bot .
COPY --from=builder /app/migrations ./migrations

# Railway автоматически устанавливает PORT через переменную окружения
EXPOSE 8080

CMD ["./bot"]