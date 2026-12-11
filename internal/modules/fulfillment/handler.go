package fulfillment

import (
	"context"
	"log/slog"
	"strconv"
	"strings"

	"lottery-bot/internal/domain"
)

type Handler struct {
	service *Service
	log     *slog.Logger
}

func NewHandler(service *Service, log *slog.Logger) *Handler {
	return &Handler{service: service, log: log}
}

// HandleConfirm обрабатывает нажатие кнопки "Подтвердить"
func (h *Handler) HandleConfirm(ctx context.Context, callback *domain.CallbackQuery, requestID int64) *domain.SendMessageRequest {
	// Безопасная проверка
	if callback.From == nil || callback.Message == nil {
		return &domain.SendMessageRequest{Text: "❌ Ошибка: не удалось определить пользователя или сообщение."}
	}

	err := h.service.Confirm(ctx, requestID, callback.From.ID)
	if err != nil {
		h.log.Error("confirm failed", "error", err, "request_id", requestID)
		return &domain.SendMessageRequest{
			ChatID: callback.Message.ChatID,
			Text:   "❌ Ошибка: " + err.Error(),
		}
	}

	return &domain.SendMessageRequest{
		ChatID: callback.Message.ChatID,
		Text:   "✅ Вы подтвердили исполнение подарка!",
	}
}

// HandleDecline обрабатывает нажатие кнопки "Отклонить"
func (h *Handler) HandleDecline(ctx context.Context, callback *domain.CallbackQuery, requestID int64) *domain.SendMessageRequest {
	// Безопасная проверка
	if callback.From == nil || callback.Message == nil {
		return &domain.SendMessageRequest{Text: "❌ Ошибка: не удалось определить пользователя или сообщение."}
	}

	err := h.service.Decline(ctx, requestID, callback.From.ID)
	if err != nil {
		h.log.Error("decline failed", "error", err, "request_id", requestID)
		return &domain.SendMessageRequest{
			ChatID: callback.Message.ChatID,
			Text:   "❌ Ошибка: " + err.Error(),
		}
	}

	return &domain.SendMessageRequest{
		ChatID: callback.Message.ChatID,
		Text:   "❌ Вы отклонили исполнение подарка.",
	}
}

// RequestFulfillmentFromCreator — вызывается, когда даритель нажимает "Исполнить" на подарке
func (h *Handler) RequestFulfillmentFromCreator(ctx context.Context, callback *domain.CallbackQuery, spinResultID int64) *domain.SendMessageRequest {
	// Безопасная проверка
	if callback.From == nil || callback.Message == nil {
		return &domain.SendMessageRequest{Text: "❌ Ошибка: не удалось определить пользователя или сообщение."}
	}

	err := h.service.RequestFulfillment(ctx, callback.From.ID, spinResultID)
	if err != nil {
		h.log.Error("request fulfillment failed", "error", err, "spin_id", spinResultID)
		return &domain.SendMessageRequest{
			ChatID: callback.Message.ChatID,
			Text:   "❌ Ошибка: " + err.Error(),
		}
	}

	return &domain.SendMessageRequest{
		ChatID: callback.Message.ChatID,
		Text:   "✅ Запрос на исполнение отправлен получателю. Ожидаем подтверждения.",
	}
}

// --- Вспомогательные функции парсинга (остались без изменений, так как работают со строками) ---

// ParseCallbackData парсит callback data вида "fulfill_confirm:123" или "fulfill_decline:123"
func ParseCallbackData(data string) (action string, requestID int64, ok bool) {
	if !strings.HasPrefix(data, "fulfill_") {
		return "", 0, false
	}
	parts := strings.Split(data, ":")
	if len(parts) != 2 {
		return "", 0, false
	}
	action = strings.TrimPrefix(parts[0], "fulfill_")
	id, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		return "", 0, false
	}
	return action, id, true
}

// ParseRequestCallback парсит callback "fulfill_request:123"
func ParseRequestCallback(data string) (spinResultID int64, ok bool) {
	if !strings.HasPrefix(data, "fulfill_request:") {
		return 0, false
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(data, "fulfill_request:"), 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}
