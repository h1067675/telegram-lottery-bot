package lottery

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"lottery-bot/internal/domain"
	"lottery-bot/internal/modules/spin"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/google/uuid"
)

type Handler struct {
	service  *Service
	fsm      *FSM
	spinRepo *spin.Repository // <-- ДОБАВИТЬ
	log      *slog.Logger
	botName  string
}

func NewHandler(service *Service, fsm *FSM, spinRepo *spin.Repository, botName string, log *slog.Logger) *Handler {
	return &Handler{service: service, fsm: fsm, spinRepo: spinRepo, botName: botName, log: log}
}

func (h *Handler) HandleCreateStart(ctx context.Context, msg *tgbotapi.Message) tgbotapi.Chattable {
	data := CreateData{State: StateCreateAwaitCount}
	h.fsm.Set(ctx, msg.From.ID, &data) // <-- Добавили &
	return tgbotapi.NewMessage(msg.Chat.ID, "🎡 Создание лотереи\n\nУкажите количество секторов на колесе (от 4 до 12):")
}

func (h *Handler) HandleCreateInput(ctx context.Context, msg *tgbotapi.Message) tgbotapi.Chattable {
	data, _ := h.fsm.Get(ctx, msg.From.ID)
	if data.State == StateCreateNone {
		return tgbotapi.NewMessage(msg.Chat.ID, "Сначала нажмите кнопку '🎡 Создать лотерею'")
	}

	switch data.State {
	case StateCreateAwaitCount:
		count, err := strconv.Atoi(strings.TrimSpace(msg.Text))
		if err != nil || count < 4 || count > 12 {
			return tgbotapi.NewMessage(msg.Chat.ID, "❌ Количество секторов должно быть числом от 4 до 12. Попробуйте еще раз:")
		}
		data.SectorsCount = count
		data.State = StateCreateAwaitPrizes
		h.fsm.Set(ctx, msg.From.ID, data)
		return tgbotapi.NewMessage(msg.Chat.ID, fmt.Sprintf("✅ Секторов: %d\n\nТеперь введите названия подарков через запятую или с новой строки.\n(Если подарков меньше, остаток заполнится '🔄 Крути ещё раз')", count))

	case StateCreateAwaitPrizes:
		prizes := splitPrizes(msg.Text)
		if len(prizes) == 0 {
			return tgbotapi.NewMessage(msg.Chat.ID, "❌ Введите хотя бы один подарок:")
		}
		if len(prizes) > data.SectorsCount {
			return tgbotapi.NewMessage(msg.Chat.ID, fmt.Sprintf("❌ Вы ввели %d подарков, а секторов всего %d. Попробуйте еще раз:", len(prizes), data.SectorsCount))
		}
		data.PrizesInput = msg.Text
		data.State = StateCreateAwaitSpins
		h.fsm.Set(ctx, msg.From.ID, data)
		return tgbotapi.NewMessage(msg.Chat.ID, "✅ Подарки сохранены.\n\nУкажите количество попыток кручения для получателя (число > 0):")

	case StateCreateAwaitSpins:
		spins, err := strconv.Atoi(strings.TrimSpace(msg.Text))
		if err != nil || spins <= 0 {
			return tgbotapi.NewMessage(msg.Chat.ID, "❌ Количество попыток должно быть числом больше 0. Попробуйте еще раз:")
		}

		// Финальное создание
		lottery, err := h.service.Create(ctx, msg.From.ID, data.SectorsCount, data.PrizesInput, spins)
		if err != nil {
			if err == ErrDailyLimit {
				h.fsm.Clear(ctx, msg.From.ID)
				return tgbotapi.NewMessage(msg.Chat.ID, "❌ Вы достигли лимита: максимум 3 активные лотереи в день.")
			}
			// НОВАЯ ОБРАБОТКА: валидация попыток
			if strings.Contains(err.Error(), "количество попыток") {
				return tgbotapi.NewMessage(msg.Chat.ID, "❌ "+err.Error()+"\n\nПопробуйте еще раз:")
			}
			h.log.Error("failed to create lottery", "error", err)
			h.fsm.Clear(ctx, msg.From.ID)
			return tgbotapi.NewMessage(msg.Chat.ID, "Произошла ошибка при создании лотереи.")
		}

		h.fsm.Clear(ctx, msg.From.ID)

		deepLink := fmt.Sprintf("https://t.me/%s?start=lot_%s", h.botName, lottery.DeepLinkToken)
		shareURL := fmt.Sprintf("https://t.me/share/url?url=%s&text=%s",
			strings.ReplaceAll(deepLink, "https://t.me/", "https://t.me/"), // fix for share
			"🎁 Дарю тебе лотерею! Крути колесо и выигрывай призы!",
		)

		m := tgbotapi.NewMessage(msg.Chat.ID, fmt.Sprintf("🎉 Лотерея успешно создана!\n\nСекторов: %d\nПопыток: %d\n\nОтправьте эту ссылку получателю:", lottery.SectorsCount, lottery.TotalSpins))
		m.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonURL("📤 Поделиться", shareURL),
			),
			tgbotapi.NewInlineKeyboardRow(
				tgbotapi.NewInlineKeyboardButtonURL("🔗 Скопировать ссылку", deepLink),
			),
		)
		return m
	}

	return tgbotapi.NewMessage(msg.Chat.ID, "Непонятная команда. Начните создание заново.")
}

func (h *Handler) HandleGiftedLotteries(ctx context.Context, msg *tgbotapi.Message) tgbotapi.Chattable {
	lotteries, err := h.service.repo.GetCreatedByUser(ctx, msg.From.ID)
	if err != nil {
		return tgbotapi.NewMessage(msg.Chat.ID, "Ошибка при загрузке лотерей.")
	}
	if len(lotteries) == 0 {
		return tgbotapi.NewMessage(msg.Chat.ID, "📭 Вы еще не дарили лотереи.")
	}

	// Показываем список лотерей с inline-кнопками
	var buttons []tgbotapi.InlineKeyboardButton
	for _, l := range lotteries {
		statusEmoji := "⏳"
		if l.Status == domain.StatusActive {
			statusEmoji = "🔄"
		} else if l.Status == domain.StatusCompleted {
			statusEmoji = "✅"
		}
		text := fmt.Sprintf("%s #%s (%d/%d попыток)", statusEmoji, l.DeepLinkToken[:6], l.TotalSpins-l.SpinsLeft, l.TotalSpins)
		buttons = append(buttons, tgbotapi.NewInlineKeyboardButtonData(
			text,
			fmt.Sprintf("gifted_lottery:%s", l.ID.String()),
		))
	}

	// Разбиваем кнопки по 1 в ряд
	var rows [][]tgbotapi.InlineKeyboardButton
	for _, b := range buttons {
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(b))
	}

	m := tgbotapi.NewMessage(msg.Chat.ID, "🎁 Ваши подаренные лотереи. Выберите одну, чтобы увидеть выигранные подарки:")
	m.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(rows...)
	return m
}

// HandleGiftedLotteryDetails — показ деталей конкретной лотереи с выигранными подарками
func (h *Handler) HandleGiftedLotteryDetails(ctx context.Context, callback *tgbotapi.CallbackQuery, lotteryIDStr string) tgbotapi.Chattable {
	lotteryID, err := uuid.Parse(lotteryIDStr)
	if err != nil {
		return tgbotapi.NewMessage(callback.Message.Chat.ID, "❌ Некорректный ID лотереи.")
	}

	// Используем spinRepo для получения выигранных подарков
	prizes, err := h.spinRepo.GetWonPrizes(ctx, lotteryID)
	if err != nil {
		h.log.Error("failed to get won prizes", "error", err)
		return tgbotapi.NewMessage(callback.Message.Chat.ID, "❌ Ошибка при загрузке подарков.")
	}

	if len(prizes) == 0 {
		return tgbotapi.NewMessage(callback.Message.Chat.ID, "📭 В этой лотерее пока не выиграно ни одного реального подарка.")
	}

	var text strings.Builder
	text.WriteString("🎁 **Выигранные подарки:**\n\n")

	var buttons []tgbotapi.InlineKeyboardButton
	for _, p := range prizes {
		statusIcon := "⏳"
		if p.FulfillmentStatus != nil {
			switch *p.FulfillmentStatus {
			case domain.FulfillmentPending:
				statusIcon = "📨"
			case domain.FulfillmentConfirmed:
				statusIcon = "✅"
			case domain.FulfillmentAutoConfirmed:
				statusIcon = "✅"
			case domain.FulfillmentDeclined:
				statusIcon = "❌"
			}
		}
		text.WriteString(fmt.Sprintf("%s %s (спин #%d)\n", statusIcon, p.PrizeName, p.SpinNumber))

		// Кнопка "Исполнить" — только если запроса ещё не было или он отклонён
		if p.FulfillmentStatus == nil || *p.FulfillmentStatus == domain.FulfillmentDeclined {
			buttons = append(buttons, tgbotapi.NewInlineKeyboardButtonData(
				fmt.Sprintf("🎯 Исполнить: %s", p.PrizeName),
				fmt.Sprintf("fulfill_request:%d", p.SpinResultID),
			))
		}
	}

	var rows [][]tgbotapi.InlineKeyboardButton
	for _, b := range buttons {
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(b))
	}

	m := tgbotapi.NewMessage(callback.Message.Chat.ID, text.String())
	m.ParseMode = "Markdown"
	if len(rows) > 0 {
		m.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(rows...)
	}
	return m
}

func (h *Handler) HandleMyLotteries(ctx context.Context, msg *tgbotapi.Message) tgbotapi.Chattable {
	lotteries, err := h.service.repo.GetReceivedByUser(ctx, msg.From.ID)
	if err != nil {
		h.log.Error("failed to get received lotteries", "error", err)
		return tgbotapi.NewMessage(msg.Chat.ID, "❌ Ошибка при загрузке ваших лотерей.")
	}

	if len(lotteries) == 0 {
		return tgbotapi.NewMessage(msg.Chat.ID, "📭 У вас пока нет принятых лотерей.\n\nПопросите друга создать лотерею и отправить вам ссылку!")
	}

	var text strings.Builder
	text.WriteString("🎡 **Ваши активные лотереи:**\n\n")

	var buttons []tgbotapi.InlineKeyboardButton
	for _, l := range lotteries {
		statusEmoji := "⏳"
		if l.Status == domain.StatusActive {
			statusEmoji = "🔄"
		} else if l.Status == domain.StatusCompleted {
			statusEmoji = "✅"
		}

		text.WriteString(fmt.Sprintf("%s Лотерея #%s\n", statusEmoji, l.DeepLinkToken))
		text.WriteString(fmt.Sprintf("   Попыток осталось: %d/%d\n", l.SpinsLeft, l.TotalSpins))
		text.WriteString(fmt.Sprintf("   Статус: %s\n\n", l.Status))

		// Добавляем кнопку для открытия Mini App (только для активных лотерей)
		if l.Status == domain.StatusActive && l.SpinsLeft > 0 {
			// URL Mini App с параметром lottery_id
			miniAppURL := fmt.Sprintf("https://username.github.io/telegram-lottery-bot/?lottery_id=%s", l.ID.String())
			buttons = append(buttons, tgbotapi.NewInlineKeyboardButtonURL(
				fmt.Sprintf("🎡 Крутить #%s", l.DeepLinkToken[:6]),
				miniAppURL,
			))
		}
	}

	// Разбиваем кнопки по 1 в ряд
	var rows [][]tgbotapi.InlineKeyboardButton
	for _, b := range buttons {
		rows = append(rows, tgbotapi.NewInlineKeyboardRow(b))
	}

	m := tgbotapi.NewMessage(msg.Chat.ID, text.String())
	m.ParseMode = "Markdown"
	if len(rows) > 0 {
		m.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(rows...)
	}
	return m
}
