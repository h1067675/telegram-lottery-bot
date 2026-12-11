# ✅ STAGE 5 — Модуль `fulfillment` (исполнение подарков)

> ⚠️ **Этот документ самодостаточен.** Требует Stage 1-4.

## 🎯 Цель этапа
Реализовать механику «Даритель хочет исполнить подарок»:
кнопка у дарителя → уведомление получателю → подтверждение/отклонение →
автоматическое подтверждение через 24 часа.

## ✅ Definition of Done
- [ ] Миграция `fulfillment_requests` применена.
- [ ] В разделе «Подаренные лотереи» → детали → у каждого выигранного подарка кнопка «Исполнить».
- [ ] При нажатии «Исполнить» создаётся `fulfillment_request` со статусом `pending`.
- [ ] Получатель получает сообщение от бота: «@creator хочет исполнить подарок "🍕 Пицца". Подтверждаете?» + кнопки [Подтвердить] [Отклонить].
- [ ] При подтверждении → статус `confirmed`, подарок помечается исполненным.
- [ ] При отклонении → статус `declined`.
- [ ] Scheduler раз в минуту проверяет `auto_confirm_at <= NOW()` и автоподтверждает.
- [ ] После автоподтверждения — статус `auto_confirmed`, уведомление обеим сторонам.
- [ ] Повторное нажатие «Исполнить» на уже запрошенный подарок → ошибка.
- [ ] Юнит-тесты на `FulfillmentService` и scheduler.

## 📦 Артефакты
~~~
internal/
├── modules/fulfillment/
│   ├── handler.go        # callback-хендлеры кнопок
│   ├── service.go
│   ├── repository.go
│   ├── dto.go
│   ├── scheduler.go      # автоподтверждение
│   └── service_test.go
├── infrastructure/scheduler/
│   └── scheduler.go      # общий планировщик (cron-like)
migrations/
├── 000005_create_fulfillment_requests.up.sql
└── 000005_create_fulfillment_requests.down.sql
~~~

## 🔧 Технические детали

### 1. Миграция
~~~sql
CREATE TABLE IF NOT EXISTS fulfillment_requests (
    id              BIGSERIAL PRIMARY KEY,
    spin_result_id  BIGINT NOT NULL REFERENCES spin_results(id),
    lottery_id      UUID NOT NULL REFERENCES lotteries(id),
    status          TEXT NOT NULL DEFAULT 'pending',
    requested_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    responded_at    TIMESTAMPTZ,
    auto_confirm_at TIMESTAMPTZ GENERATED ALWAYS AS (requested_at + INTERVAL '24 hours') STORED
);

CREATE INDEX idx_fulfillment_status ON fulfillment_requests(status);
CREATE INDEX idx_fulfillment_auto ON fulfillment_requests(auto_confirm_at)
    WHERE status = 'pending';
~~~

### 2. Статусы
~~~go
type FulfillmentStatus string

const (
    StatusPending       FulfillmentStatus = "pending"
    StatusConfirmed     FulfillmentStatus = "confirmed"
    StatusDeclined      FulfillmentStatus = "declined"
    StatusAutoConfirmed FulfillmentStatus = "auto_confirmed"
)
~~~

### 3. `FulfillmentService.Request`
~~~go
func (s *Service) Request(ctx context.Context, creatorID int64, spinResultID int64) error {
    // 1. Проверить: spin_result существует, lottery.creator_id == creatorID
    // 2. Проверить: нет уже существующего pending/confirmed запроса на этот spin_result
    // 3. INSERT fulfillment_request
    // 4. Отправить уведомление получателю через Telegram
}
~~~

### 4. Уведомление получателю
~~~go
msg := tgbotapi.NewMessage(receiverTelegramID,
    fmt.Sprintf("@%s хочет исполнить подарок «%s». Подтверждаете?",
        creatorUsername, prizeName))
msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
    tgbotapi.NewInlineKeyboardRow(
        tgbotapi.NewInlineKeyboardButtonData("✅ Подтвердить",
            fmt.Sprintf("fulfill_confirm:%d", requestID)),
        tgbotapi.NewInlineKeyboardButtonData("❌ Отклонить",
            fmt.Sprintf("fulfill_decline:%d", requestID)),
    ),
)
bot.Send(msg)
~~~

### 5. Scheduler автоподтверждения
~~~go
// internal/infrastructure/scheduler/scheduler.go
type Scheduler struct {
    interval time.Duration
    jobs     []Job
}

func (s *Scheduler) Start(ctx context.Context) {
    ticker := time.NewTicker(s.interval)
    defer ticker.Stop()
    for {
        select {
        case <-ctx.Done(): return
        case <-ticker.C:
            for _, job := range s.jobs { job.Run(ctx) }
        }
    }
}

// internal/modules/fulfillment/scheduler.go
type AutoConfirmJob struct { repo *Repository, bot *tgbotapi.BotAPI }

func (j *AutoConfirmJob) Run(ctx context.Context) {
    requests, _ := j.repo.FindExpiredPending(ctx) // auto_confirm_at <= NOW()
    for _, req := range requests {
        j.repo.UpdateStatus(ctx, req.ID, StatusAutoConfirmed)
        // Уведомить обе стороны
    }
}
~~~

### 6. Запуск scheduler в `main.go`
~~~go
sched := scheduler.New(1 * time.Minute)
sched.Register(fulfillment.NewAutoConfirmJob(fulfillRepo, bot))
go sched.Start(ctx)
~~~

## 🧪 Как тестировать
1. Создать лотерею, принять, покрутить → получить 2 реальных подарка.
2. Даритель заходит в «Подаренные лотереи» → жмёт «Исполнить» на одном.
3. Получатель получает сообщение → жмёт «Подтвердить» → статус `confirmed`.
4. Даритель жмёт «Исполнить» на втором → получатель игнорирует.
5. Подождать 24 часа (или вручную сдвинуть `requested_at` в БД для теста).
6. Scheduler помечает как `auto_confirmed`, обе стороны получают уведомление.

## 🚫 Что НЕ входит
* ❌ Финальное уведомление при `spins_left = 0` — Stage 6.

## ➡️ Переход к следующему этапу
После DoD — открываем `STAGE_6_NOTIFICATION_MODULE.md`.