# 🗺 Master Plan — Telegram Lottery Bot

## 🎯 Цель проекта
Реализовать Telegram-бота с Mini App для кастомных лотерей, следуя принципу
**модульной вертикальной архитектуры**: каждый бизнес-модуль — независимый срез,
который можно разрабатывать, тестировать и деплоить изолированно.

## 📐 Принципы
1. **Self-contained stages** — каждый этап описан в отдельном файле `STAGE_N_*.md`,
   достаточном для выполнения без чтения других документов.
2. **Vertical slices** — модуль = handler + service + repository + dto + tests.
3. **No cross-stage coupling** — новый модуль не ломает существующие.
4. **DoD (Definition of Done)** — этап считается завершённым только после прохождения
   всех критериев приёмки.

## 📅 Этапы

| № | Этап | Файл плана | Ключевой результат |
|---|------|------------|--------------------|
| 1 | Инфраструктура | `STAGE_1_INFRASTRUCTURE.md` | Postgres + Redis, `main.go`, миграции, конфиги, логгер. |
| 2 | Модуль `user` | `STAGE_2_USER_MODULE.md` | Онбординг по deep-link, регистрация, FSM «Принять подарок». |
| 3 | Модуль `lottery` | `STAGE_3_LOTTERY_MODULE.md` | Создание лотерей, FSM, deep-link, «Подаренные лотереи». |
| 4 | Модуль `spin` + Mini App | `STAGE_4_SPIN_AND_MINIAPP.md` | HTTP API спинов, React-колесо, подтверждение результата. |
| 5 | Модуль `fulfillment` | `STAGE_5_FULFILLMENT_MODULE.md` | Запросы на исполнение, scheduler автоподтверждения (24ч). |
| 6 | Модуль `notification` | `STAGE_6_NOTIFICATION_MODULE.md` | Финальное уведомление Дарителю при `spins_left = 0`. |
| 7 | Деплой и полировка | `STAGE_7_DEPLOY_AND_POLISH.md` | GitHub Pages, бэкенд на VPS, rate-limit, тесты. |

## 🔗 Зависимости между этапами
~~~
Stage 1 (infra)
   ↓
Stage 2 (user) ← prerequisite для Stage 3
   ↓
Stage 3 (lottery) ← prerequisite для Stage 4
   ↓
Stage 4 (spin + miniapp) ← prerequisite для Stage 5
   ↓
Stage 5 (fulfillment)
   ↓
Stage 6 (notification)
   ↓
Stage 7 (deploy)
~~~

## 🧪 Сквозной сценарий (E2E)
Проверяется после Stage 6:
1. User A создаёт лотерею (6 секторов, 3 попытки).
2. User A отправляет deep-link User B.
3. User B переходит → онбординг → принимает.
4. User B крутит колесо 3 раза (1 раз «Крути ещё раз» — попытка не списывается).
5. User A видит выпавшие подарки → жмёт «Исполнить» на одном.
6. User B получает запрос → подтверждает.
7. Через 24ч другой подарок автоподтверждается.
8. User A получает финальное уведомление.
9. Лотерея → `status = completed`.

## 📦 Артефакты проекта
* `docs/REQUIREMENTS.md` — требования
* `docs/MASTER_PLAN.md` — этот файл
* `docs/STAGE_N_*.md` — планы этапов
* `cmd/`, `internal/`, `miniapp/` — код
* `docker-compose.yml`, `Makefile`, `.env.example`