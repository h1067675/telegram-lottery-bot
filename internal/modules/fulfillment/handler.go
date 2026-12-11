package fulfillment

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Handler struct {
	service *Service
	log     *slog.Logger
}

func NewHandler(service *Service, log *slog.Logger) *Handler {
	return &Handler{service: service, log: log}
}

// HandleConfirm обрабатывает нажатие кнопки "Подтвердить"
func (h *Handler) HandleConfirm(ctx context.Context, callback *tgbotapi.CallbackQuery, requestID int64) tgbotapi.Chattable {
	err := h.service.Confirm(ctx, requestID, callback.From.ID)
	if err != nil {
		h.log.Error("confirm failed", "error", err, "request_id", requestID)
		return tgbotapi.NewMessage(callback.Message.Chat.ID, "❌ Ошибка: "+err.Error())
	}

	msg := tgbotapi.NewMessage(callback.Message.Chat.ID, "✅ Вы подтвердили исполнение подарка!")
	return msg
}

// HandleDecline обрабатывает нажатие кнопки "Отклонить"
func (h *Handler) HandleDecline(ctx context.Context, callback *tgbotapi.CallbackQuery, requestID int64) tgbotapi.Chattable {
	err := h.service.Decline(ctx, requestID, callback.From.ID)
	if err != nil {
		h.log.Error("decline failed", "error", err, "request_id", requestID)
		return tgbotapi.NewMessage(callback.Message.Chat.ID, "❌ Ошибка: "+err.Error())
	}

	msg := tgbotapi.NewMessage(callback.Message.Chat.ID, "❌ Вы отклонили исполнение подарка.")
	return msg
}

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

// RequestFulfillmentFromCreator — вызывается, когда даритель нажимает "Исполнить" на подарке
func (h *Handler) RequestFulfillmentFromCreator(ctx context.Context, callback *tgbotapi.CallbackQuery, spinResultID int64) tgbotapi.Chattable {
	err := h.service.RequestFulfillment(ctx, callback.From.ID, spinResultID)
	if err != nil {
		h.log.Error("request fulfillment failed", "error", err, "spin_id", spinResultID)
		return tgbotapi.NewMessage(callback.Message.Chat.ID, "❌ Ошибка: "+err.Error())
	}

	msg := tgbotapi.NewMessage(callback.Message.Chat.ID, "✅ Запрос на исполнение отправлен получателю. Ожидаем подтверждения.")
	return msg
}

// Вспомогательная функция для парсинга callback "fulfill_request:123"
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

// Для совместимости (используется в логах)
var _ = fmt.Sprintf
