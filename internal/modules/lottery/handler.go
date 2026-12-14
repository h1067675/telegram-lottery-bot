package lottery

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"strconv"
	"strings"

	"lottery-bot/internal/domain"
	"lottery-bot/internal/modules/notification"
	"lottery-bot/internal/modules/spin"

	"github.com/google/uuid"
)

type Handler struct {
	service      *Service
	fsm          *FSM
	spinRepo     *spin.Repository
	notifService *notification.Service // <-- ДОБАВЛЕНО
	log          *slog.Logger
	botName      string
	miniAppURL   string
}

func NewHandler(service *Service, fsm *FSM, spinRepo *spin.Repository, notifService *notification.Service, botName string, miniAppURL string, log *slog.Logger) *Handler {
	return &Handler{
		service:      service,
		fsm:          fsm,
		spinRepo:     spinRepo,
		notifService: notifService, // <-- ДОБАВЛЕНО
		botName:      botName,
		miniAppURL:   miniAppURL,
		log:          log,
	}
}

func (h *Handler) HandleCreateStart(ctx context.Context, msg *domain.Message) *domain.SendMessageRequest {
	data := CreateData{State: StateCreateAwaitName}
	h.fsm.Set(ctx, msg.From.ID, &data)
	return &domain.SendMessageRequest{
		ChatID: msg.ChatID,
		Text:   "🎡 Создание лотереи\n\nСначала введите название для вашей лотереи (например, 'День рождения' или 'Новогодняя'):",
	}
}

func (h *Handler) HandleCreateInput(ctx context.Context, msg *domain.Message) *domain.SendMessageRequest {
	data, _ := h.fsm.Get(ctx, msg.From.ID)
	if data.State == StateCreateNone {
		return &domain.SendMessageRequest{
			ChatID: msg.ChatID,
			Text:   "Сначала нажмите кнопку '🎡 Создать лотерею'",
		}
	}

	switch data.State {
	case StateCreateAwaitName:
		name := strings.TrimSpace(msg.Text)
		if len(name) == 0 || len(name) > 100 {
			return &domain.SendMessageRequest{
				ChatID: msg.ChatID,
				Text:   "❌ Название должно быть от 1 до 100 символов. Попробуйте еще раз:",
			}
		}
		data.Name = name
		data.State = StateCreateAwaitCount
		h.fsm.Set(ctx, msg.From.ID, data)
		return &domain.SendMessageRequest{
			ChatID:    msg.ChatID,
			Text:      fmt.Sprintf("✅ Название: <b>%s</b>\n\nТеперь укажите количество секторов на колесе (от 4 до 12):", name),
			ParseMode: "HTML",
		}

	case StateCreateAwaitCount:
		count, err := strconv.Atoi(strings.TrimSpace(msg.Text))
		if err != nil || count < 4 || count > 12 {
			return &domain.SendMessageRequest{
				ChatID: msg.ChatID,
				Text:   "❌ Количество секторов должно быть числом от 4 до 12. Попробуйте еще раз:",
			}
		}
		data.SectorsCount = count
		data.State = StateCreateAwaitPrizes
		h.fsm.Set(ctx, msg.From.ID, data)
		return &domain.SendMessageRequest{
			ChatID: msg.ChatID,
			Text:   fmt.Sprintf("✅ Секторов: %d\n\nТеперь введите названия подарков через запятую или с новой строки.\n(Если подарков меньше, остаток заполнится '🔄 Крути ещё раз')", count),
		}

	case StateCreateAwaitPrizes:
		prizes := splitPrizes(msg.Text)
		if len(prizes) == 0 {
			return &domain.SendMessageRequest{
				ChatID: msg.ChatID,
				Text:   "❌ Введите хотя бы один подарок:",
			}
		}
		if len(prizes) > data.SectorsCount {
			return &domain.SendMessageRequest{
				ChatID: msg.ChatID,
				Text:   fmt.Sprintf("❌ Вы ввели %d подарков, а секторов всего %d. Попробуйте еще раз:", len(prizes), data.SectorsCount),
			}
		}
		data.PrizesInput = msg.Text
		data.State = StateCreateAwaitSpins
		h.fsm.Set(ctx, msg.From.ID, data)
		return &domain.SendMessageRequest{
			ChatID: msg.ChatID,
			Text:   "✅ Подарки сохранены.\n\nУкажите количество попыток кручения для получателя (число > 0):",
		}

	case StateCreateAwaitSpins:
		spins, err := strconv.Atoi(strings.TrimSpace(msg.Text))
		if err != nil || spins <= 0 {
			return &domain.SendMessageRequest{
				ChatID: msg.ChatID,
				Text:   "❌ Количество попыток должно быть числом больше 0. Попробуйте еще раз:",
			}
		}
		data.TotalSpins = spins
		data.State = StateCreateAwaitMaxWins
		h.fsm.Set(ctx, msg.From.ID, data)
		return &domain.SendMessageRequest{
			ChatID: msg.ChatID,
			Text:   fmt.Sprintf("✅ Попыток: %d\n\nТеперь укажите максимальное количество активных (не исполненных) подарков одновременно (число > 0 и < %d):\n\nЭто означает, что получатель сможет крутить колесо, пока количество активных подарков меньше этого числа.", spins, spins),
		}

	case StateCreateAwaitMaxWins:
		maxWins, err := strconv.Atoi(strings.TrimSpace(msg.Text))
		if err != nil || maxWins <= 0 {
			return &domain.SendMessageRequest{
				ChatID: msg.ChatID,
				Text:   "❌ Количество должно быть числом больше 0. Попробуйте еще раз:",
			}
		}
		if maxWins >= data.TotalSpins {
			return &domain.SendMessageRequest{
				ChatID: msg.ChatID,
				Text:   fmt.Sprintf("❌ Максимум активных подарков (%d) должен быть меньше количества попыток (%d). Попробуйте еще раз:", maxWins, data.TotalSpins),
			}
		}
		data.MaxWinsPerDay = maxWins
		lottery, err := h.service.Create(ctx, msg.From.ID, data.Name, data.SectorsCount, data.PrizesInput, data.TotalSpins, data.MaxWinsPerDay)
		if err != nil {
			if err == ErrDailyLimit {
				h.fsm.Clear(ctx, msg.From.ID)
				return &domain.SendMessageRequest{
					ChatID: msg.ChatID,
					Text:   "❌ Вы достигли лимита: максимум 3 активные лотереи в день.",
				}
			}
			if strings.Contains(err.Error(), "количество попыток") || strings.Contains(err.Error(), "максимальное количество активных") {
				return &domain.SendMessageRequest{
					ChatID: msg.ChatID,
					Text:   "❌ " + err.Error() + "\n\nПопробуйте еще раз:",
				}
			}
			h.log.Error("failed to create lottery", "error", err)
			h.fsm.Clear(ctx, msg.From.ID)
			return &domain.SendMessageRequest{
				ChatID: msg.ChatID,
				Text:   "Произошла ошибка при создании лотереи.",
			}
		}

		h.fsm.Clear(ctx, msg.From.ID)

		deepLink := fmt.Sprintf("https://t.me/%s?start=lot_%s", h.botName, lottery.DeepLinkToken)
		shareURL := fmt.Sprintf("https://t.me/share/url?url=%s&text=%s",
			deepLink,
			"🎁 Дарю тебе лотерею! Крути колесо и выигрывай призы!",
		)

		return &domain.SendMessageRequest{
			ChatID:    msg.ChatID,
			Text:      fmt.Sprintf("🎉 Лотерея <b>%s</b> успешно создана!\n\nСекторов: %d\nПопыток: %d\nМакс. активных подарков: %d\n\nОтправьте эту ссылку получателю:", lottery.Name, lottery.SectorsCount, lottery.TotalSpins, lottery.MaxWinsPerDay),
			ParseMode: "HTML",
			ReplyMarkup: domain.NewInlineKeyboardMarkup(
				[]domain.InlineKeyboardButton{
					domain.NewInlineKeyboardButtonURL("📤 Поделиться", shareURL),
				},
				[]domain.InlineKeyboardButton{
					domain.NewInlineKeyboardButtonURL("🔗 Скопировать ссылку", deepLink),
				},
			),
		}
	}

	return &domain.SendMessageRequest{
		ChatID: msg.ChatID,
		Text:   "Непонятная команда. Начните создание заново.",
	}
}

func (h *Handler) HandleGiftedLotteries(ctx context.Context, msg *domain.Message) *domain.SendMessageRequest {
	lotteries, err := h.service.repo.GetCreatedByUser(ctx, msg.From.ID)
	if err != nil {
		return &domain.SendMessageRequest{
			ChatID: msg.ChatID,
			Text:   "Ошибка при загрузке лотерей.",
		}
	}
	if len(lotteries) == 0 {
		return &domain.SendMessageRequest{
			ChatID: msg.ChatID,
			Text:   "📭 Вы еще не дарили лотереи.",
		}
	}

	var rows [][]domain.InlineKeyboardButton
	for _, l := range lotteries {
		statusEmoji := "⏳"
		switch l.Status {
		case domain.StatusActive:
			statusEmoji = "🔄"
		case domain.StatusCompleted:
			statusEmoji = "✅"
		}
		text := fmt.Sprintf("%s %s (%d/%d попыток)", statusEmoji, l.Name, l.TotalSpins-l.SpinsLeft, l.TotalSpins)
		rows = append(rows, []domain.InlineKeyboardButton{
			domain.NewInlineKeyboardButtonCallback(text, fmt.Sprintf("gifted_lottery:%s", l.ID.String())),
		})
	}

	return &domain.SendMessageRequest{
		ChatID:      msg.ChatID,
		Text:        "🎁 <b>Ваши подаренные лотереи.</b> Выберите одну, чтобы увидеть выигранные подарки:",
		ParseMode:   "HTML",
		ReplyMarkup: domain.NewInlineKeyboardMarkup(rows...),
	}
}

func (h *Handler) HandleGiftedLotteryDetails(ctx context.Context, callback *domain.CallbackQuery, lotteryIDStr string) *domain.SendMessageRequest {
	if callback.Message == nil {
		return &domain.SendMessageRequest{Text: "❌ Ошибка: сообщение не найдено."}
	}
	lotteryID, err := uuid.Parse(lotteryIDStr)
	if err != nil {
		return &domain.SendMessageRequest{
			ChatID: callback.Message.ChatID,
			Text:   "❌ Некорректный ID лотереи.",
		}
	}
	prizes, err := h.spinRepo.GetWonPrizes(ctx, lotteryID)
	if err != nil {
		h.log.Error("failed to get won prizes", "error", err)
		return &domain.SendMessageRequest{
			ChatID: callback.Message.ChatID,
			Text:   "❌ Ошибка при загрузке подарков.",
		}
	}
	if len(prizes) == 0 {
		return &domain.SendMessageRequest{
			ChatID: callback.Message.ChatID,
			Text:   "📭 В этой лотерее пока не выиграно ни одного реального подарка.",
		}
	}

	var text strings.Builder
	text.WriteString("🎁 <b>Выигранные подарки:</b>\n\n")
	var rows [][]domain.InlineKeyboardButton
	for _, p := range prizes {
		statusIcon := "⏳"
		if p.FulfillmentStatus != nil {
			switch *p.FulfillmentStatus {
			case domain.FulfillmentPending:
				statusIcon = "📨"
			case domain.FulfillmentConfirmed, domain.FulfillmentAutoConfirmed:
				statusIcon = "✅"
			case domain.FulfillmentDeclined:
				statusIcon = "❌"
			}
		}
		text.WriteString(fmt.Sprintf("%s %s (спин #%d)\n", statusIcon, p.PrizeName, p.SpinNumber))
		if p.FulfillmentStatus == nil || *p.FulfillmentStatus == domain.FulfillmentDeclined {
			rows = append(rows, []domain.InlineKeyboardButton{
				domain.NewInlineKeyboardButtonCallback(fmt.Sprintf("🎯 Исполнить: %s", p.PrizeName), fmt.Sprintf("fulfill_request:%d", p.SpinResultID)),
			})
		}
	}

	req := &domain.SendMessageRequest{
		ChatID:    callback.Message.ChatID,
		Text:      text.String(),
		ParseMode: "HTML",
	}
	if len(rows) > 0 {
		req.ReplyMarkup = domain.NewInlineKeyboardMarkup(rows...)
	}
	return req
}

func (h *Handler) HandleMyLotteries(ctx context.Context, msg *domain.Message) *domain.SendMessageRequest {
	lotteries, err := h.service.repo.GetReceivedByUser(ctx, msg.From.ID)
	if err != nil {
		h.log.Error("failed to get received lotteries", "error", err)
		return &domain.SendMessageRequest{
			ChatID: msg.ChatID,
			Text:   "❌ Ошибка при загрузке ваших лотерей.",
		}
	}
	if len(lotteries) == 0 {
		return &domain.SendMessageRequest{
			ChatID: msg.ChatID,
			Text:   "📭 У вас пока нет принятых лотерей.\n\nПопросите друга создать лотерею и отправить вам ссылку!",
		}
	}

	var text strings.Builder
	text.WriteString("🎡 <b>Ваши активные лотереи:</b>\n\n")

	var rows [][]domain.InlineKeyboardButton
	for _, l := range lotteries {
		statusEmoji := "⏳"
		switch l.Status {
		case domain.StatusActive:
			statusEmoji = "🔄"
		case domain.StatusCompleted:
			statusEmoji = "✅"
		}
		text.WriteString(fmt.Sprintf("%s <b>%s</b>\n", statusEmoji, l.Name))
		text.WriteString(fmt.Sprintf("   Попыток осталось: %d/%d\n", l.SpinsLeft, l.TotalSpins))
		text.WriteString(fmt.Sprintf("   Статус: %s\n\n", l.Status))

		var row []domain.InlineKeyboardButton

		if l.Status == domain.StatusActive && l.SpinsLeft > 0 {
			miniAppURL := fmt.Sprintf("%s?lottery_id=%s&lottery_name=%s", h.miniAppURL, l.ID.String(), url.QueryEscape(l.Name))
			row = append(row, domain.NewInlineKeyboardButtonWebApp(fmt.Sprintf("🎡 Крутить %s", l.Name), miniAppURL))
		}

		row = append(row, domain.NewInlineKeyboardButtonCallback("🎁 Мои подарки", fmt.Sprintf("my_prizes:%s", l.ID.String())))

		rows = append(rows, row)
	}

	req := &domain.SendMessageRequest{
		ChatID:    msg.ChatID,
		Text:      text.String(),
		ParseMode: "HTML",
	}
	if len(rows) > 0 {
		req.ReplyMarkup = domain.NewInlineKeyboardMarkup(rows...)
	}
	return req
}

func (h *Handler) HandleMyPrizes(ctx context.Context, callback *domain.CallbackQuery, lotteryIDStr string) *domain.SendMessageRequest {
	if callback.Message == nil {
		return &domain.SendMessageRequest{Text: "❌ Ошибка: сообщение не найдено."}
	}

	lotteryID, err := uuid.Parse(lotteryIDStr)
	if err != nil {
		return &domain.SendMessageRequest{
			ChatID: callback.Message.ChatID,
			Text:   "❌ Некорректный ID лотереи.",
		}
	}

	prizes, err := h.spinRepo.GetWonPrizes(ctx, lotteryID)
	if err != nil {
		h.log.Error("failed to get won prizes", "error", err)
		return &domain.SendMessageRequest{
			ChatID: callback.Message.ChatID,
			Text:   "❌ Ошибка при загрузке подарков.",
		}
	}

	if len(prizes) == 0 {
		return &domain.SendMessageRequest{
			ChatID: callback.Message.ChatID,
			Text:   "📭 В этой лотерее пока не выиграно ни одного реального подарка.",
		}
	}

	var text strings.Builder
	text.WriteString("🎁 <b>Ваши выигранные подарки:</b>\n\n")
	var rows [][]domain.InlineKeyboardButton

	for _, p := range prizes {
		statusIcon := "⏳"
		if p.FulfillmentStatus != nil {
			switch *p.FulfillmentStatus {
			case domain.FulfillmentPending:
				statusIcon = "📨"
			case domain.FulfillmentConfirmed, domain.FulfillmentAutoConfirmed:
				statusIcon = "✅"
			case domain.FulfillmentDeclined:
				statusIcon = "❌"
			}
		}
		text.WriteString(fmt.Sprintf("%s %s (спин #%d)\n", statusIcon, p.PrizeName, p.SpinNumber))

		if p.FulfillmentStatus == nil || *p.FulfillmentStatus == domain.FulfillmentDeclined {
			rows = append(rows, []domain.InlineKeyboardButton{
				domain.NewInlineKeyboardButtonCallback(fmt.Sprintf("✅ Отметить исполненным: %s", p.PrizeName), fmt.Sprintf("receiver_confirm:%d", p.SpinResultID)),
			})
		}
	}

	req := &domain.SendMessageRequest{
		ChatID:    callback.Message.ChatID,
		Text:      text.String(),
		ParseMode: "HTML",
	}
	if len(rows) > 0 {
		req.ReplyMarkup = domain.NewInlineKeyboardMarkup(rows...)
	}
	return req
}

func (h *Handler) HandleReceiverConfirm(ctx context.Context, callback *domain.CallbackQuery, spinIDStr string) *domain.SendMessageRequest {
	if callback.Message == nil {
		return &domain.SendMessageRequest{Text: "❌ Ошибка: сообщение не найдено."}
	}

	spinID, err := strconv.ParseInt(spinIDStr, 10, 64)
	if err != nil {
		return &domain.SendMessageRequest{
			ChatID: callback.Message.ChatID,
			Text:   "❌ Некорректный ID подарка.",
		}
	}

	prize, err := h.spinRepo.GetSpinByID(ctx, spinID)
	if err != nil {
		h.log.Error("failed to get spin by id", "error", err)
		return &domain.SendMessageRequest{
			ChatID: callback.Message.ChatID,
			Text:   "❌ Ошибка при загрузке подарка.",
		}
	}

	return &domain.SendMessageRequest{
		ChatID:    callback.Message.ChatID,
		Text:      fmt.Sprintf("⚠️ <b>Вы уверены, что хотите отметить подарок как исполненный?</b>\n\n🎁 %s\n\nПосле подтверждения создатель лотереи получит уведомление.", prize.PrizeName),
		ParseMode: "HTML",
		ReplyMarkup: domain.NewInlineKeyboardMarkup(
			[]domain.InlineKeyboardButton{
				domain.NewInlineKeyboardButtonCallback("✅ Да, исполнено", fmt.Sprintf("receiver_confirmed:%d", spinID)),
				domain.NewInlineKeyboardButtonCallback("❌ Отмена", fmt.Sprintf("receiver_cancel:%d", spinID)),
			},
		),
	}
}

// 🚀 ИСПРАВЛЕНО: Правильная передача lotteryID в MarkFulfillmentPending
func (h *Handler) HandleReceiverConfirmed(ctx context.Context, callback *domain.CallbackQuery, spinIDStr string) *domain.SendMessageRequest {
	if callback.Message == nil {
		return &domain.SendMessageRequest{Text: "❌ Ошибка: сообщение не найдено."}
	}

	spinID, err := strconv.ParseInt(spinIDStr, 10, 64)
	if err != nil {
		return &domain.SendMessageRequest{
			ChatID: callback.Message.ChatID,
			Text:   "❌ Некорректный ID подарка.",
		}
	}

	prize, err := h.spinRepo.GetSpinByID(ctx, spinID)
	if err != nil {
		h.log.Error("failed to get spin by id", "error", err)
		return &domain.SendMessageRequest{
			ChatID: callback.Message.ChatID,
			Text:   "❌ Ошибка при загрузке подарка.",
		}
	}

	// Получаем lottery_id напрямую из спина
	lotteryID, err := h.spinRepo.GetLotteryIDBySpinID(ctx, spinID)
	if err != nil {
		h.log.Error("failed to get lottery id", "error", err)
		return &domain.SendMessageRequest{
			ChatID: callback.Message.ChatID,
			Text:   "❌ Ошибка при загрузке лотереи.",
		}
	}

	// 🚀 Передаем оба параметра: spinID и lotteryID
	if err := h.spinRepo.MarkFulfillmentPending(ctx, spinID, lotteryID); err != nil {
		h.log.Error("failed to mark fulfillment pending", "error", err)
		return &domain.SendMessageRequest{
			ChatID: callback.Message.ChatID,
			Text:   "❌ Ошибка при сохранении статуса.",
		}
	}

	// Уведомляем создателя
	if h.notifService != nil {
		if err := h.notifService.NotifyCreatorAboutReceiverConfirmation(ctx, lotteryID, prize.PrizeName, prize.SpinNumber); err != nil {
			h.log.Error("failed to notify creator", "error", err)
		}
	}

	return &domain.SendMessageRequest{
		ChatID:    callback.Message.ChatID,
		Text:      fmt.Sprintf("✅ Подарок <b>%s</b> отмечен как исполненный!\n\nСоздатель лотереи получил уведомление.", prize.PrizeName),
		ParseMode: "HTML",
	}
}

func (h *Handler) HandleReceiverCancel(ctx context.Context, callback *domain.CallbackQuery, spinIDStr string) *domain.SendMessageRequest {
	return &domain.SendMessageRequest{
		ChatID: callback.Message.ChatID,
		Text:   "❌ Отменено.",
	}
}
