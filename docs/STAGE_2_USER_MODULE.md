# 👤 STAGE 2 — Модуль `user` (онбординг)

> ⚠️ **Этот документ самодостаточен.** Требует выполнения Stage 1.
> Не требует чтения других планов.

## 🎯 Цель этапа
Реализовать регистрацию пользователей и онбординг по deep-link.
Пользователь, перешедший по ссылке `t.me/bot?start=lot_<token>`, должен:
1. Увидеть сообщение «Хотите принять подарок от @creator?»
2. Нажать «Принять» → зарегистрироваться в БД → привязаться к лотерее.
3. Получить главное меню с кнопкой **«Мои лотереи»** (пока заглушка).

## ✅ Definition of Done
- [ ] Миграция `users` применена.
- [ ] Бот отвечает на `/start` без параметров — показывает приветствие + «Мои лотереи».
- [ ] Бот обрабатывает `/start lot_<token>` — показывает «Принять подарок?».
- [ ] При нажатии «Принять» пользователь создаётся в БД (если его нет).
- [ ] Токен лотереи сохраняется в user-сессии (для Stage 3).
- [ ] Повторный `/start` не создаёт дубликат пользователя.
- [ ] Telegram ID, username, first_name сохраняются.
- [ ] Юнит-тесты на `UserService`.

## 📦 Артефакты
~~~
internal/
├── modules/user/
│   ├── handler.go        # /start deep-link, кнопки
│   ├── service.go        # бизнес-логика
│   ├── repository.go     # SQL-запросы
│   ├── dto.go            # User, CreateUserRequest
│   ├── fsm.go            # состояния FSM
│   └── handler_test.go
├── delivery/bot/
│   └── router.go         # регистрация хендлеров user-модуля
migrations/
├── 000001_create_users.up.sql
└── 000001_create_users.down.sql
~~~

## 🔧 Технические детали

### 1. Миграция `000001_create_users.up.sql`
~~~sql
CREATE TABLE IF NOT EXISTS users (
    id              BIGSERIAL PRIMARY KEY,
    telegram_id     BIGINT UNIQUE NOT NULL,
    username        TEXT,
    first_name      TEXT,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_telegram_id ON users(telegram_id);
~~~

### 2. `internal/domain/user.go`
~~~go
type User struct {
    ID         int64
    TelegramID int64
    Username   string
    FirstName  string
    CreatedAt  time.Time
}
~~~

### 3. `internal/modules/user/repository.go`
* `GetByTelegramID(telegramID int64) (*domain.User, error)`
* `Create(u *domain.User) error`
* `Upsert(u *domain.User) error` — создаёт или обновляет username/first_name.

### 4. `internal/modules/user/service.go`
~~~go
func (s *Service) EnsureUser(ctx context.Context, tgUser *tgbotapi.User) (*domain.User, error) {
    existing, err := s.repo.GetByTelegramID(ctx, tgUser.ID)
    if err == nil { return existing, nil }
    if !errors.Is(err, ErrUserNotFound) { return nil, err }

    u := &domain.User{
        TelegramID: tgUser.ID,
        Username:   tgUser.UserName,
        FirstName:  tgUser.FirstName,
    }
    if err := s.repo.Create(ctx, u); err != nil { return nil, err }
    return u, nil
}
~~~

### 5. `internal/modules/user/fsm.go` — состояния
~~~go
type State string

const (
    StateNone             State = "none"
    StateAwaitLotteryAccept State = "await_lottery_accept"
)

// Храним состояние в Redis с TTL 10 минут
// Ключ: fsm:user:<telegram_id>
// Значение: JSON { state, payload }
~~~

### 6. `internal/modules/user/handler.go`
~~~go
func (h *Handler) HandleStart(msg *tgbotapi.Message) {
    // 1. EnsureUser
    // 2. Если есть аргумент lot_<token>:
    //    - Сохранить токен в FSM-сессии
    //    - Показать «Хотите принять подарок?» + inline-кнопка «Принять»
    // 3. Если без аргумента:
    //    - Показать главное меню: [Мои лотереи]
}

func (h *Handler) HandleAcceptLottery(callback *tgbotapi.CallbackQuery) {
    // 1. Прочитать токен из FSM
    // 2. Сохранить pending_receiver в lotteries (Stage 3)
    // 3. Очистить FSM
    // 4. Показать главное меню
}
~~~

### 7. Главное меню
~~~go
keyboard := tgbotapi.NewReplyKeyboard(
    tgbotapi.NewKeyboardButtonRow(
        tgbotapi.NewKeyboardButton("🎁 Мои лотереи"),
    ),
)
// На Stage 3 кнопка будет работать. Пока — заглушка «Пока пусто».
~~~

### 8. Регистрация в `internal/delivery/bot/router.go`
~~~go
func RegisterUserHandlers(bot *tgbotapi.BotAPI, h *user.Handler, fsm *user.FSM) {
    // Маршрутизация /start и callback "accept_lottery"
}
~~~

## 🧪 Как тестировать
1. Запустить бота (`make run`).
2. Написать боту `/start` → увидеть приветствие + кнопку «Мои лотереи».
3. Написать `/start lot_abc123` → увидеть «Хотите принять подарок?» + кнопку «Принять».
4. Нажать «Принять» → увидеть главное меню.
5. Проверить БД: `SELECT * FROM users;` — пользователь создан.
6. Повторить `/start` — дубликата нет.

## 🚫 Что НЕ входит
* ❌ Создание лотерей — Stage 3.
* ❌ Реальная привязка к лотерее (таблицы lotteries ещё нет) — сохраняем только токен в FSM.
* ❌ Раздел «Мои лотереи» с реальными данными — Stage 3.

## ➡️ Переход к следующему этапу
После DoD — открываем `STAGE_3_LOTTERY_MODULE.md`.