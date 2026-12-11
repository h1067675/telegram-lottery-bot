# 🎁 STAGE 3 — Модуль `lottery` (создание и управление)

> ⚠️ **Этот документ самодостаточен.** Требует выполнения Stage 1 и Stage 2.

## 🎯 Цель этапа
Реализовать создание лотерей через FSM, генерацию deep-link,
раздел «Подаренные лотереи» и «Мои лотереи» (пока без вращения).
Лимит: 3 активные лотереи на пользователя в день.

## ✅ Definition of Done
- [ ] Миграции `lotteries`, `lottery_sectors` применены.
- [ ] Кнопка «Создать лотерею» в главном меню.
- [ ] FSM создания: количество секторов → названия подарков → количество попыток → получатель.
- [ ] Валидация: 4 ≤ секторов ≤ 12, подарки — текст + эмодзи (без картинок).
- [ ] Автоматическое заполнение оставшихся секторов `"🔄 Крути ещё раз"`.
- [ ] Генерация уникального `deep_link_token` (8 символов, URL-safe).
- [ ] Бот возвращает ссылку `t.me/bot?start=lot_<token>` + inline-кнопку «Поделиться».
- [ ] Лимит 3 лотереи/день — проверка в сервисе, понятная ошибка при превышении.
- [ ] Раздел «Подаренные лотереи» — список с inline-кнопками.
- [ ] При входе в лотерею — список выпавших подарков (пока пустой, т.к. спинов нет).
- [ ] Кнопка «Мои лотереи» у получателя показывает список принятых (пока пусто).
- [ ] Юнит-тесты на `LotteryService` (валидация, лимиты).

## 📦 Артефакты
~~~
internal/
├── modules/lottery/
│   ├── handler.go        # FSM, кнопки, разделы
│   ├── service.go        # создание, валидация, лимиты
│   ├── repository.go     # SQL
│   ├── dto.go
│   ├── fsm.go
│   └── handler_test.go
migrations/
├── 000002_create_lotteries.up.sql
├── 000002_create_lotteries.down.sql
├── 000003_create_lottery_sectors.up.sql
└── 000003_create_lottery_sectors.down.sql
~~~

## 🔧 Технические детали

### 1. Миграции
~~~sql
-- 000002_create_lotteries.up.sql
CREATE TABLE IF NOT EXISTS lotteries (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    creator_id      BIGINT NOT NULL REFERENCES users(id),
    receiver_id     BIGINT REFERENCES users(id),
    sectors_count   INT NOT NULL CHECK (sectors_count BETWEEN 4 AND 12),
    total_spins     INT NOT NULL CHECK (total_spins > 0),
    spins_left      INT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'pending',
    deep_link_token TEXT UNIQUE NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at    TIMESTAMPTZ
);

CREATE INDEX idx_lotteries_creator ON lotteries(creator_id);
CREATE INDEX idx_lotteries_receiver ON lotteries(receiver_id);
CREATE INDEX idx_lotteries_token ON lotteries(deep_link_token);
CREATE INDEX idx_lotteries_created ON lotteries(created_at);

-- 000003_create_lottery_sectors.up.sql
CREATE TABLE IF NOT EXISTS lottery_sectors (
    id              BIGSERIAL PRIMARY KEY,
    lottery_id      UUID NOT NULL REFERENCES lotteries(id) ON DELETE CASCADE,
    position        INT NOT NULL,
    prize_name      TEXT NOT NULL,
    is_free_spin    BOOLEAN NOT NULL DEFAULT FALSE,
    UNIQUE (lottery_id, position)
);
~~~

### 2. FSM создания
Состояния:
~~~
await_sectors_count   → ввод числа 4-12
await_prizes          → ввод подарков по одному (кнопка «Готово»)
await_spins_count     → ввод числа попыток (≥ 1)
await_receiver        → выбор получателя (reply-контакт или username)
~~~

Пример диалога:
~~~
Бот: Сколько секторов на колесе? (4-12)
Юзер: 6
Бот: Введите подарки по одному. Когда закончите — нажмите «Готово».
     Сектор 1/6:
Юзер: 🍕 Пицца
Бот: Сектор 2/6:
Юзер: 🎬 Кино
Юзер: [Готово]
Бот: Оставшиеся 4 сектора будут «🔄 Крути ещё раз». Сколько попыток кручения?
Юзер: 3
Бот: Кому дарим? Отправьте контакт или @username.
Юзер: @alice
Бот: ✅ Лотерея создана! Ссылка: t.me/bot?start=lot_Ab3xY9zQ
     [Поделиться]
~~~

### 3. `LotteryService.Create`
~~~go
func (s *Service) Create(ctx context.Context, req CreateLotteryRequest) (*domain.Lottery, error) {
    // 1. Проверить лимит: SELECT COUNT(*) FROM lotteries
    //    WHERE creator_id = ? AND created_at > NOW() - INTERVAL '24 hours'
    //    AND status != 'completed'
    //    Если >= 3 → ErrDailyLimitExceeded
    // 2. Сгенерировать deep_link_token (8 символов, crypto/rand)
    // 3. Заполнить недостающие сектора "🔄 Крути ещё раз"
    // 4. Транзакция: INSERT lottery + INSERT sectors
    // 5. Вернуть lottery
}
~~~

### 4. Генерация токена
~~~go
func generateToken() (string, error) {
    b := make([]byte, 6)
    if _, err := rand.Read(b); err != nil { return "", err }
    return base64.RawURLEncoding.EncodeToString(b), nil // 8 символов
}
~~~

### 5. Раздел «Подаренные лотереи»
~~~go
// Список с inline-кнопками:
// [Лотерея от @alice — 2/3 попыток] [Лотерея от @bob — 0/5 попыток]
// При клике — детали: список выпавших подарков (пока пусто)
~~~

### 6. Обработка deep-link в user-модуле (Stage 2)
На Stage 2 мы сохраняли токен в FSM. Теперь в user-модуле добавляем:
~~~go
// При нажатии «Принять»:
// 1. Найти лотерею по токену
// 2. Проверить: status = 'pending', receiver_id IS NULL
// 3. UPDATE lotteries SET receiver_id = ?, status = 'active'
// 4. Очистить FSM
~~~

### 7. Кнопка «Поделиться»
~~~go
shareURL := fmt.Sprintf("https://t.me/share/url?url=%s&text=%s",
    url.QueryEscape(deepLink),
    url.QueryEscape("Дарю тебе лотерею! 🎁"),
)
inlineKeyboard := tgbotapi.NewInlineKeyboardMarkup(
    tgbotapi.NewInlineKeyboardRow(
        tgbotapi.NewInlineKeyboardButtonURL("📤 Поделиться", shareURL),
    ),
)
~~~

## 🧪 Как тестировать
1. Создать лотерею: 6 секторов, 2 подарка, 3 попытки → 4 сектора «Крути ещё раз».
2. Получить deep-link, перейти по нему другим аккаунтом.
3. Принять подарок → в БД `receiver_id` заполнен, `status = 'active'`.
4. В «Подаренных лотереях» видеть созданную лотерею.
5. В «Моих лотереях» у получателя видеть принятую.
6. Попытаться создать 4-ю лотерею за день → получить ошибку «Лимит 3 лотереи в день».

## 🚫 Что НЕ входит
* ❌ Вращение колеса — Stage 4.
* ❌ Исполнение подарков — Stage 5.
* ❌ Финальные уведомления — Stage 6.

## ➡️ Переход к следующему этапу
После DoD — открываем `STAGE_4_SPIN_AND_MINIAPP.md`.