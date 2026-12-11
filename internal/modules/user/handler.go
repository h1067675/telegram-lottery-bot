package user

import (
	"context"
	"log/slog"
	"strings"

	"lottery-bot/internal/domain"
	"lottery-bot/internal/modules/lottery"
)

type Handler struct {
	service        *Service
	fsm            *FSM
	lotteryService *lottery.Service
	log            *slog.Logger
}

func NewHandler(service *Service, fsm *FSM, lotteryService *lottery.Service, log *slog.Logger) *Handler {
	return &Handler{
		service:        service,
		fsm:            fsm,
		lotteryService: lotteryService,
		log:            log,
	}
}

func (h *Handler) HandleStart(ctx context.Context, msg *domain.Message) *domain.SendMessageRequest {
	// Безопасная проверка: From может быть nil в редких случаях (например, сообщения из каналов)
	if msg.From == nil {
		h.log.Warn("received message without user info")
		return &domain.SendMessageRequest{
			ChatID: msg.ChatID,
			Text:   "Произошла ошибка: не удалось определить пользователя.",
		}
	}

	// 1. Регистрируем или обновляем пользователя
	user, err := h.service.EnsureUser(ctx, msg.From.ID, msg.From.Username, msg.From.FirstName)
	if err != nil {
		h.log.Error("failed to ensure user", "error", err)
		return &domain.SendMessageRequest{
			ChatID: msg.ChatID,
			Text:   "Произошла ошибка. Попробуйте позже.",
		}
	}
	h.log.Info("user ensured", "telegram_id", user.TelegramID)

	// 2. Проверяем, есть ли deep-link (например, /start lot_abc123)
	if strings.HasPrefix(msg.Text, "/start lot_") {
		token := strings.TrimPrefix(msg.Text, "/start lot_")

		// Сохраняем токен в FSM, чтобы знать, какую лотерею пользователь хочет принять
		if err := h.fsm.SetState(ctx, msg.From.ID, StateAwaitLotteryAccept, token); err != nil {
			h.log.Error("failed to set fsm state", "error", err)
		}

		return &domain.SendMessageRequest{
			ChatID: msg.ChatID,
			Text:   "🎁 Вам хотят подарить лотерею!\n\nНажмите кнопку ниже, чтобы принять подарок.",
			ReplyMarkup: domain.NewInlineKeyboardMarkup(
				[]domain.InlineKeyboardButton{
					domain.NewInlineKeyboardButtonCallback("✅ Принять подарок", "accept_lottery"),
				},
			),
		}
	}

	// 3. Обычный запуск или возврат в главное меню
	return h.buildMainMenu(msg.ChatID)
}

func (h *Handler) HandleAcceptLottery(ctx context.Context, callback *domain.CallbackQuery) *domain.SendMessageRequest {
	if callback.From == nil || callback.Message == nil {
		h.log.Warn("received callback without user or message info")
		return &domain.SendMessageRequest{
			ChatID: callback.Message.ChatID, // Fallback, though ChatID might be 0
			Text:   "❌ Произошла внутренняя ошибка.",
		}
	}

	data, err := h.fsm.GetState(ctx, callback.From.ID)
	if err != nil || data.State != StateAwaitLotteryAccept {
		return &domain.SendMessageRequest{
			ChatID: callback.Message.ChatID,
			Text:   "❌ Сессия истекла или не найдена. Попросите отправить ссылку заново.",
		}
	}

	token := data.Payload
	_, err = h.lotteryService.Accept(ctx, token, callback.From.ID)
	if err != nil {
		h.log.Error("failed to accept lottery", "error", err)
		return &domain.SendMessageRequest{
			ChatID: callback.Message.ChatID,
			Text:   "❌ Не удалось принять лотерею. Возможно, она уже была принята или не существует.",
		}
	}

	h.fsm.Clear(ctx, callback.From.ID)

	return &domain.SendMessageRequest{
		ChatID:      callback.Message.ChatID,
		Text:        "🎉 Подарок принят! Теперь вы можете крутить колесо в разделе '📭 Мои лотереи'.",
		ReplyMarkup: h.buildMainMenuKeyboard(),
	}
}

func (h *Handler) HandleMyLotteries(ctx context.Context, msg *domain.Message) *domain.SendMessageRequest {
	// Заглушка для Stage 2 (с добавлением клавиатуры для удобства)
	return &domain.SendMessageRequest{
		ChatID:      msg.ChatID,
		Text:        "📭 У вас пока нет активных лотерей. Они появятся здесь, когда вы примете подарок!",
		ReplyMarkup: h.buildMainMenuKeyboard(),
	}
}

func (h *Handler) buildMainMenu(chatID int64) *domain.SendMessageRequest {
	return &domain.SendMessageRequest{
		ChatID:      chatID,
		Text:        "👋 Добро пожаловать в Lottery Bot!\n\nЗдесь вы можете создавать лотереи и участвовать в них.",
		ReplyMarkup: h.buildMainMenuKeyboard(),
	}
}

func (h *Handler) buildMainMenuKeyboard() domain.ReplyKeyboardMarkup {
	return domain.NewReplyKeyboardMarkup(
		true,  // ResizeKeyboard
		false, // OneTimeKeyboard
		[]domain.KeyboardButton{
			domain.NewKeyboardButton("🎡 Создать лотерею"),
			domain.NewKeyboardButton("📭 Мои лотереи"),
		},
		[]domain.KeyboardButton{
			domain.NewKeyboardButton("🎁 Подаренные лотереи"),
		},
	)
}
