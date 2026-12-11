package httpserver

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"lottery-bot/internal/modules/spin"
)

type TelegramUser struct {
	ID        int64  `json:"id"`
	FirstName string `json:"first_name"`
	Username  string `json:"username"`
}

// TelegramAuthMiddleware валидирует initData от Telegram Mini App
// и кладет telegram_id в контекст.
func TelegramAuthMiddleware(botToken string, log *slog.Logger) func(http.Handler) http.Handler {
	secretKey := hmacSHA256([]byte("WebAppData"), []byte(botToken))

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			log.Info("DEBUG HEADERS",
				"path", r.URL.Path,
				"X-Telegram-Init-Data", r.Header.Get("X-Telegram-Init-Data"),
				"X-Dev-Telegram-Id", r.Header.Get("X-Dev-Telegram-Id"),
				"Origin", r.Header.Get("Origin"),
			)

			initData := r.Header.Get("X-Telegram-Init-Data")
			if initData == "" {
				// В dev-режиме разрешаем тестовый заголовок
				if r.Header.Get("X-Dev-Telegram-Id") != "" {
					id, _ := strconv.ParseInt(r.Header.Get("X-Dev-Telegram-Id"), 10, 64)
					ctx := spin.ContextWithTelegramID(r.Context(), id)
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
				http.Error(w, "missing X-Telegram-Init-Data", http.StatusUnauthorized)
				return
			}

			params, err := url.ParseQuery(initData)
			if err != nil {
				http.Error(w, "invalid init data", http.StatusBadRequest)
				return
			}

			hash := params.Get("hash")
			params.Del("hash")

			// Формируем data-check-string
			var parts []string
			for k, v := range params {
				parts = append(parts, k+"="+v[0])
			}
			sort.Strings(parts)
			dataCheckString := strings.Join(parts, "\n")

			// Проверяем HMAC
			mac := hmac.New(sha256.New, secretKey)
			mac.Write([]byte(dataCheckString))
			expectedHash := hex.EncodeToString(mac.Sum(nil))

			if !hmac.Equal([]byte(expectedHash), []byte(hash)) {
				log.Warn("invalid telegram init data signature")
				http.Error(w, "invalid signature", http.StatusUnauthorized)
				return
			}

			// Парсим user
			userJSON := params.Get("user")
			var tgUser TelegramUser
			if err := json.Unmarshal([]byte(userJSON), &tgUser); err != nil {
				http.Error(w, "invalid user data", http.StatusBadRequest)
				return
			}

			ctx := spin.ContextWithTelegramID(r.Context(), tgUser.ID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func hmacSHA256(key, data []byte) []byte {
	h := hmac.New(sha256.New, key)
	h.Write(data)
	return h.Sum(nil)
}
