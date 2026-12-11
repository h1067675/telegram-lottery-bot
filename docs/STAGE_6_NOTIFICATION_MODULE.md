# 🔔 STAGE 6 — Модуль `notification` (финальные уведомления)

> ⚠️ **Этот документ самодостаточен.** Требует Stage 1-5.

## 🎯 Цель этапа
Отправить Дарителю **одно финальное уведомление** со сводкой, когда
`spins_left = 0`. Пометить лотерею как `completed`, когда все реальные
подарки исполнены.

## ✅ Definition of Done
- [ ] При уменьшении `spins_left` до 0 (в `SpinService`) — триггер уведомления.
- [ ] Уведомление содержит: список всех выигранных подарков + их статус исполнения.
- [ ] Уведомление отправляется **один раз** (флаг `final_notification_sent` в lotteries).
- [ ] Лотерея помечается `completed`, когда:
    - `spins_left = 0`, **И**
    - все реальные подарки имеют статус `confirmed` или `auto_confirmed`.
- [ ] Проверка статуса лотереи после каждого подтверждения/автоподтверждения.
- [ ] Юнит-тесты на логику завершения.

## 📦 Артефакты
~~~
internal/
├── modules/notification/
│   ├── service.go        # отправка финального уведомления
│   ├── repository.go
│   └── service_test.go
migrations/
├── 000006_add_final_notification_flag.up.sql
└── 000006_add_final_notification_flag.down.sql
~~~

## 🔧 Технические детали

### 1. Миграция
~~~sql
ALTER TABLE lotteries
    ADD COLUMN IF NOT EXISTS final_notification_sent BOOLEAN NOT NULL DEFAULT FALSE;
~~~

### 2. Триггер в `SpinService.DoSpin`
~~~go
// После уменьшения spins_left:
if lottery.SpinsLeft == 0 && !lottery.FinalNotificationSent {
    s.notifier.SendFinalSummary(ctx, lottery)
    s.repo.MarkFinalNotificationSent(ctx, lottery.ID)
}
~~~

### 3. Формат уведомления
~~~
🎉 Лотерея завершена!

Все 5 попыток использованы. Вот что выиграл @alice:

🍕 Пицца — ✅ исполнено
🎬 Кино — ✅ исполнено (авто)
🎁 Сюрприз — ⏳ ожидает исполнения
🔄 Крути ещё раз — (x2)

Исполните оставшиеся подарки в разделе «Подаренные лотереи».
~~~

### 4. Проверка завершения лотереи
~~~go
// Вызывается после каждого изменения статуса fulfillment_request:
func (s *Service) tryCompleteLottery(ctx context.Context, lotteryID uuid.UUID) error {
    lottery, _ := s.repo.GetLottery(ctx, lotteryID)
    if lottery.Status == "completed" { return nil }
    if lottery.SpinsLeft > 0 { return nil }

    pending, _ := s.fulfillRepo.CountPendingByLottery(ctx, lotteryID)
    if pending > 0 { return nil } // ещё есть незавершённые запросы

    return s.repo.UpdateStatus(ctx, lotteryID, "completed", time.Now())
}
~~~

## 🧪 Как тестировать
1. Создать лотерею с 3 попытками, 2 реальными подарками.
2. Принять, покрутить 3 раза (1 раз «Крути ещё раз»).
3. После 3-го спина (реального) Даритель получает финальное уведомление.
4. Повторный спин невозможен (кнопка disabled).
5. Исполнить все подарки → лотерея → `status = completed`.

## 🚫 Что НЕ входит
* ❌ Деплой — Stage 7.

## ➡️ Переход к следующему этапу
После DoD — открываем `STAGE_7_DEPLOY_AND_POLISH.md`.