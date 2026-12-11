# 🎡 STAGE 4 — Модуль `spin` + Telegram Mini App

> ⚠️ **Этот документ самодостаточен.** Требует Stage 1-3.

## 🎯 Цель этапа
Реализовать HTTP API для вращения колеса и React Mini App с анимацией.
Бэкенд генерирует случайный угол и сектор, фронт анимирует вращение,
затем отправляет confirm. Попытка тратится только на реальный подарок.

## ✅ Definition of Done
- [ ] Миграция `spin_results` применена.
- [ ] HTTP API:
    - `POST /api/spin` → `{spin_id, target_angle, sector_position, prize_name, is_free_spin}`
    - `POST /api/spin/confirm` → `{success, spins_left}`
- [ ] Redis-блокировка по `lottery_id` на время спина (защита от параллельных запросов).
- [ ] Проверка `spins_left > 0` перед спином.
- [ ] Уменьшение `spins_left` только если `is_free_spin = false`.
- [ ] Mini App на React + Vite + @telegram-apps/sdk.
- [ ] Колесо отрисовывается из секторов, переданных с бэкенда.
- [ ] Анимация вращения на `target_angle` (CSS transform, ~4 секунды).
- [ ] После анимации — автоматический `/api/spin/confirm`.
- [ ] Отображение результата: название подарка или «Крути ещё раз».
- [ ] Если `spins_left = 0` — кнопка «Крутить» становится неактивной.
- [ ] Деплой Mini App на GitHub Pages (GitHub Actions).
- [ ] CORS настроен для домена GitHub Pages.
- [ ] Юнит-тесты на `SpinService`.

## 📦 Артефакты
~~~
internal/
├── modules/spin/
│   ├── handler.go        # HTTP handlers
│   ├── service.go        # генерация угла, валидация
│   ├── repository.go
│   ├── dto.go
│   └── service_test.go
├── delivery/http/
│   ├── router.go         # регистрация /api/spin
│   └── middleware.go     # auth by Telegram init data
miniapp/
├── src/
│   ├── app/App.tsx
│   ├── pages/Wheel/
│   │   ├── Wheel.tsx
│   │   ├── Wheel.animation.ts
│   │   └── Wheel.api.ts
│   ├── shared/
│   │   ├── api.ts        # axios instance
│   │   └── telegram.ts   # TMA SDK wrapper
│   └── main.tsx
├── index.html
├── package.json
├── vite.config.ts
├── tsconfig.json
└── .github/workflows/deploy-pages.yml
migrations/
├── 000004_create_spin_results.up.sql
└── 000004_create_spin_results.down.sql
~~~

## 🔧 Технические детали

### 1. Миграция
~~~sql
CREATE TABLE IF NOT EXISTS spin_results (
    id              BIGSERIAL PRIMARY KEY,
    lottery_id      UUID NOT NULL REFERENCES lotteries(id),
    spin_number     INT NOT NULL,
    sector_id       BIGINT NOT NULL REFERENCES lottery_sectors(id),
    prize_name      TEXT NOT NULL,
    is_free_spin    BOOLEAN NOT NULL,
    target_angle    DOUBLE PRECISION NOT NULL,
    confirmed       BOOLEAN NOT NULL DEFAULT FALSE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_spin_results_lottery ON spin_results(lottery_id);
~~~

### 2. Генерация угла
~~~go
func (s *Service) DoSpin(ctx context.Context, lotteryID uuid.UUID, userID int64) (*SpinResult, error) {
    // 1. Redis LOCK (SETNX, TTL 10s) по lottery_id
    // 2. Загрузить lottery + sectors
    // 3. Проверить: receiver_id == userID, status = 'active', spins_left > 0
    // 4. Выбрать случайный сектор (crypto/rand)
    // 5. Вычислить target_angle:
    //    sectorAngle = 360 / sectors_count
    //    centerOfSector = sector.position * sectorAngle + sectorAngle/2
    //    // Чтобы стрелка (сверху) указала на сектор, колесо должно повернуться на:
    //    targetAngle = 360 - centerOfSector
    //    // + несколько полных оборотов для красоты:
    //    targetAngle += 360 * (5 + rand(0..3))
    //    // + небольшой jitter для естественности:
    //    targetAngle += rand(-sectorAngle*0.3, sectorAngle*0.3)
    // 6. INSERT spin_results
    // 7. Если !is_free_spin → UPDATE lotteries SET spins_left = spins_left - 1
    // 8. Освободить lock
    // 9. Вернуть SpinResult
}
~~~

### 3. HTTP handler `/api/spin`
~~~go
func (h *Handler) Spin(w http.ResponseWriter, r *http.Request) {
    // 1. Auth: проверить Telegram initData (подпись) → получить user_id
    // 2. Прочитать lottery_id из body
    // 3. Вызвать service.DoSpin
    // 4. Ответ: JSON {spin_id, target_angle, prize_name, is_free_spin}
}
~~~

### 4. Auth middleware (Telegram initData)
~~~go
// Проверка подписи initData по секрету бота
// Извлечение user.id
// Reference: https://core.telegram.org/bots/webapps#validating-data-received-via-the-mini-app
~~~

### 5. `/api/spin/confirm`
~~~go
func (h *Handler) Confirm(w http.ResponseWriter, r *http.Request) {
    // 1. Auth
    // 2. Прочитать {spin_id, landed_sector_id}
    // 3. Загрузить spin_result
    // 4. Проверить: sector_id == landed_sector_id
    //    Если нет → пометить как подозрительный (лог + можно бан)
    // 5. UPDATE spin_results SET confirmed = true
    // 6. Загрузить актуальный spins_left
    // 7. Ответ: {success: true, spins_left: N}
}
~~~

### 6. Mini App: `Wheel.tsx`
~~~tsx
// 1. При монтировании: TMA SDK ready(), получить initData
// 2. Загрузить список секторов лотереи (GET /api/lottery/:id/sectors)
// 3. Отрисовать SVG-колесо с секторами
// 4. По клику «Крутить»:
//    - POST /api/spin → получить target_angle
//    - Запустить анимацию: transform: rotate(${target_angle}deg)
//      transition: transform 4s cubic-bezier(0.17, 0.67, 0.12, 0.99)
//    - По окончании анимации (onTransitionEnd):
//      POST /api/spin/confirm
//    - Показать результат
//    - Если spins_left === 0 → disable кнопки
//    - Если is_free_spin → показать «Крути ещё раз», не уменьшать счётчик
~~~

### 7. `vite.config.ts`
~~~ts
export default defineConfig({
  base: '/lottery-bot/',  // для GitHub Pages
  plugins: [react()],
})
~~~

### 8. GitHub Actions `.github/workflows/deploy-pages.yml`
~~~yaml
name: Deploy Mini App to Pages
on:
  push:
    branches: [main]
    paths: ['miniapp/**']
jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with: { node-version: 20 }
      - run: cd miniapp && npm ci && npm run build
      - uses: actions/upload-pages-artifact@v3
        with: { path: miniapp/dist }
      - uses: actions/deploy-pages@v4
~~~

### 9. Настройка BotFather
* `/newapp` → указать URL `https://username.github.io/lottery-bot/`
* Привязать к боту

### 10. CORS
На бэкенде разрешить origin `https://username.github.io`:
~~~go
corsMiddleware := cors.New(cors.Options{
    AllowedOrigins: []string{cfg.MiniApp.URL},
    AllowedMethods: []string{"POST", "GET"},
    AllowedHeaders: []string{"Content-Type", "X-Telegram-Init-Data"},
})
~~~

## 🧪 Как тестировать
1. Локально: `npm run dev` в `miniapp/`, бэкенд на `:8080`.
2. Открыть Mini App через Telegram (или Web App Debugger).
3. Крутить колесо 3 раза → убедиться, что `spins_left` уменьшается только на реальных подарках.
4. Проверить в БД: `spin_results` содержит правильные `target_angle` и `confirmed = true`.
5. Попробовать отправить фейковый `landed_sector_id` → бэкенд должен отклонить.
6. Запушить в main → GitHub Pages задеплоил статику.

## 🚫 Что НЕ входит
* ❌ Исполнение подарков — Stage 5.
* ❌ Финальные уведомления — Stage 6.

## ➡️ Переход к следующему этапу
После DoD — открываем `STAGE_5_FULFILLMENT_MODULE.md`.