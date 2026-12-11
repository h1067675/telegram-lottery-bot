package user

import (
	"context"
	"log/slog"
	"strings"

	"lottery-bot/internal/modules/lottery"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Handler struct {
	service        *Service
	fsm            *FSM
	lotteryService *lottery.Service // <-- ДОБАВИТЬ
	log            *slog.Logger
}

func NewHandler(service *Service, fsm *FSM, lotteryService *lottery.Service, log *slog.Logger) *Handler {
	return &Handler{service: service, fsm: fsm, lotteryService: lotteryService, log: log}
}

func (h *Handler) HandleStart(ctx context.Context, msg *tgbotapi.Message) tgbotapi.Chattable {
	// 1. Регистрируем или обновляем пользователя
	user, err := h.service.EnsureUser(ctx, msg.From.ID, msg.From.UserName, msg.From.FirstName)
	if err != nil {
		h.log.Error("failed to ensure user", "error", err)
		return tgbotapi.NewMessage(msg.Chat.ID, "Произошла ошибка. Попробуйте позже.")
	}
	h.log.Info("user ensured", "telegram_id", user.TelegramID)

	// 2. Проверяем, есть ли deep-link (например, /start lot_abc123)
	text := msg.Text
	if strings.HasPrefix(text, "/start lot_") {
		token := strings.TrimPrefix(text, "/start lot_")
		// Сохраняем токен в FSM, чтобы знать, какую лотерею пользователь хочет принять
		if err := h.fsm.SetState(ctx, msg.From.ID, StateAwaitLotteryAccept, token); err != nil {
			h.log.Error("failed to set fsm state", "error", err)
		}

		m := tgbotapi.NewMessage(msg.Chat.ID, "🎁 Вам хотят подарить лотерею!\n\nНажмите кнопку ниже, чтобы принять подарок.")
		m.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonData("✅ Принять подарок", "accept_lottery"),
			),
		)
		return m
	}

	// 3. Обычный запуск или возврат в главное меню
	return h.buildMainMenu(msg.Chat.ID)
}

func (h *Handler) HandleAcceptLottery(ctx context.Context, callback *tgbotapi.CallbackQuery) tgbotapi.Chattable {
	data, err := h.fsm.GetState(ctx, callback.From.ID)
	if err != nil || data.State != StateAwaitLotteryAccept {
		return tgbotapi.NewMessage(callback.Message.Chat.ID, "❌ Сессия истекла или не найдена. Попросите отправить ссылку заново.")
	}

	token := data.Payload
	_, err = h.lotteryService.Accept(ctx, token, callback.From.ID)
	if err != nil {
		h.log.Error("failed to accept lottery", "error", err)
		return tgbotapi.NewMessage(callback.Message.Chat.ID, "❌ Не удалось принять лотерею. Возможно, она уже была принята или не существует.")
	}

	h.fsm.Clear(ctx, callback.From.ID)

	m := tgbotapi.NewMessage(callback.Message.Chat.ID, "🎉 Подарок принят! Теперь вы можете крутить колесо в разделе '📭 Мои лотереи'.")
	m.ReplyMarkup = h.buildMainMenuKeyboard()
	return m
}

func (h *Handler) HandleMyLotteries(ctx context.Context, msg *tgbotapi.Message) tgbotapi.Chattable {
	// Заглушка для Stage 2
	return tgbotapi.NewMessage(msg.Chat.ID, "📭 У вас пока нет активных лотерей. Они появятся здесь, когда вы примете подарок!")
}

func (h *Handler) buildMainMenu(chatID int64) tgbotapi.MessageConfig {
	m := tgbotapi.NewMessage(chatID, "👋 Добро пожаловать в Lottery Bot!\n\nЗдесь вы можете создавать лотереи и участвовать в них.")
	m.ReplyMarkup = h.buildMainMenuKeyboard()
	return m
}

func (h *Handler) buildMainMenuKeyboard() tgbotapi.ReplyKeyboardMarkup {
	return tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("🎡 Создать лотерею"), // <-- ИЗМЕНЕНО: 🎁 -> 🎡
			tgbotapi.NewKeyboardButton("📭 Мои лотереи"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("🎁 Подаренные лотереи"),
		),
	)
}
