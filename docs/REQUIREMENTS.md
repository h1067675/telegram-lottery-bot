# 🎡 Telegram Lottery Bot — Требования

## 📌 Общее описание
Telegram-бот для создания, дарения и розыгрыша кастомных лотерей.
Управление — через кнопки бота, визуализация колеса — через **Telegram Mini App (TMA)**.

## 🛠 Стек
* **Backend:** Go (модульная вертикальная архитектура)
* **DB:** PostgreSQL + golang-migrate
* **Cache/Locks:** Redis (обязательно — для блокировок спинов и сессий)
* **Bot API:** go-telegram-bot-api
* **Mini App:** React + TypeScript + Vite + @telegram-apps/sdk
* **Хостинг фронта:** GitHub Pages (статика)
* **Хостинг бэка:** VPS / Render / Railway
* **Конфиги:** .env + viper

## 👥 Роли
* **Даритель (Creator)** — создаёт и отправляет лотерею.
* **Получатель (Receiver)** — принимает лотерею и крутит колесо.
* ⚠️ Один Telegram-аккаунт может быть одновременно и дарителем, и получателем.

## 📋 Функциональные требования

### 1. Даритель
1. Создаёт лотерею:
   * Секторов: **4–12**.
   * Заполняет сектора подарками (текст + эмодзи, без картинок).
   * Если подарков меньше секторов — остаток = `"🔄 Крути ещё раз"`.
   * Указывает количество попыток для Получателя.
2. Дарит через **deep-link** `t.me/bot?start=lot_<token>`.
3. В **«Подаренных лотереях»** видит список + выпавшие подарки.
4. Жмёт **«Исполнить»** → Получателю приходит запрос.

### 2. Получатель
1. Переходит по ссылке → **онбординг**: «Принять подарок?» → /start → привязка.
2. В **«Моих лотереях»** — список (от кого, выиграно, осталось попыток).
3. Выбор лотереи → **Mini App** с колесом.
4. Вращение:
   * Бэкенд генерирует **случайный угол** и **сектор**.
   * Фронт анимирует на этот угол.
   * Фронт отправляет **confirm** с landed_sector_id — бэкенд сверяет.
   * **«Крути ещё раз» НЕ списывает попытку.**
   * Реальный подарок → попытка −1.
5. Подтверждение исполнения: кнопки **«Подтвердить / Отклонить»**.
   * **Таймаут 24 часа** → автоподтверждение.
6. При `spins_left = 0` → Дарителю приходит **одно финальное уведомление** со сводкой.

### 3. Завершение
Лотерея `completed`, когда: попытки исчерпаны **И** все реальные подарки исполнены.

### 4. Ограничения
* ❌ Отмена/редактирование после отправки.
* ❌ Добавление попыток после начала вращения.
* 🚦 **Лимит:** 3 активные лотереи на создание в день на пользователя.
* 🌐 **Язык:** только русский.

## 🗄 Схема PostgreSQL

~~~sql
CREATE TABLE users (
    id              BIGSERIAL PRIMARY KEY,
    telegram_id     BIGINT UNIQUE NOT NULL,
    username        TEXT,
    first_name      TEXT,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE lotteries (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    creator_id      BIGINT REFERENCES users(id),
    receiver_id     BIGINT REFERENCES users(id),
    sectors_count   INT CHECK (sectors_count BETWEEN 4 AND 12),
    total_spins     INT NOT NULL CHECK (total_spins > 0),
    spins_left      INT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'pending',
    deep_link_token TEXT UNIQUE NOT NULL,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    completed_at    TIMESTAMPTZ
);

CREATE TABLE lottery_sectors (
    id              BIGSERIAL PRIMARY KEY,
    lottery_id      UUID REFERENCES lotteries(id) ON DELETE CASCADE,
    position        INT NOT NULL,
    prize_name      TEXT NOT NULL,
    is_free_spin    BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE TABLE spin_results (
    id              BIGSERIAL PRIMARY KEY,
    lottery_id      UUID REFERENCES lotteries(id),
    spin_number     INT NOT NULL,
    sector_id       BIGINT REFERENCES lottery_sectors(id),
    prize_name      TEXT NOT NULL,
    is_free_spin    BOOLEAN NOT NULL,
    target_angle    FLOAT NOT NULL,
    confirmed       BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE fulfillment_requests (
    id              BIGSERIAL PRIMARY KEY,
    spin_result_id  BIGINT REFERENCES spin_results(id),
    lottery_id      UUID REFERENCES lotteries(id),
    status          TEXT NOT NULL DEFAULT 'pending',
    requested_at    TIMESTAMPTZ DEFAULT NOW(),
    responded_at    TIMESTAMPTZ,
    auto_confirm_at TIMESTAMPTZ GENERATED ALWAYS AS (requested_at + INTERVAL '24 hours') STORED
);
~~~

## 🏗 Структура проекта
~~~
lottery-bot/
├── cmd/bot/main.go
├── internal/
│   ├── config/
│   ├── domain/
│   ├── pkg/{logger,errors,random}
│   ├── infrastructure/{postgres,telegram,redis,scheduler}
│   ├── delivery/{http,bot}
│   └── modules/{user,lottery,spin,fulfillment,notification}
├── miniapp/                         # React + Vite (деплоится на GitHub Pages)
├── migrations/
├── docs/
├── docker-compose.yml
├── Makefile
└── .env.example
~~~