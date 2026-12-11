package telegram

import (
	"context"
	"log/slog"

	"lottery-bot/internal/domain"

	telego "github.com/mymmrac/telego"
)

// TelegoAdapter реализует интерфейс domain.TelegramBot с использованием библиотеки telego.
type TelegoAdapter struct {
	bot *telego.Bot
	log *slog.Logger
}

// NewTelegoAdapter создает новый адаптер и инициализирует бота.
func NewTelegoAdapter(token string, log *slog.Logger) (*TelegoAdapter, error) {
	bot, err := telego.NewBot(token, telego.WithDefaultDebugLogger())
	if err != nil {
		return nil, err
	}
	return &TelegoAdapter{bot: bot, log: log}, nil
}

// Bot возвращает инстанс telego.Bot (нужен только для цикла обработки обновлений в bot.go)
func (a *TelegoAdapter) Bot() *telego.Bot {
	return a.bot
}

// SendMessage реализует метод интерфейса domain.TelegramBot
func (a *TelegoAdapter) SendMessage(ctx context.Context, req *domain.SendMessageRequest) (*domain.Message, error) {
	params := telego.SendMessageParams{
		ChatID:    telego.ChatID{ID: req.ChatID},
		Text:      req.Text,
		ParseMode: req.ParseMode,
	}

	// Маппинг нашей абстрактной клавиатуры в клавиатуру telego
	if req.ReplyMarkup != nil {
		params.ReplyMarkup = a.mapReplyMarkup(req.ReplyMarkup)
	}

	// Передаем указатель на params, как того требует telego
	sentMsg, err := a.bot.SendMessage(ctx, &params)
	if err != nil {
		return nil, err
	}

	// Возвращаем упрощенное доменное сообщение
	return &domain.Message{
		MessageID: sentMsg.MessageID,
		ChatID:    sentMsg.Chat.ID,
		Text:      sentMsg.Text,
	}, nil
}

// AnswerCallbackQuery реализует метод интерфейса domain.TelegramBot
func (a *TelegoAdapter) AnswerCallbackQuery(ctx context.Context, req *domain.AnswerCallbackRequest) error {
	params := telego.AnswerCallbackQueryParams{
		CallbackQueryID: req.CallbackID,
		Text:            req.Text,
		ShowAlert:       req.ShowAlert,
	}
	// Передаем указатель на params
	return a.bot.AnswerCallbackQuery(ctx, &params)
}

// --- Внутренние методы маппинга (скрывают сложность telego) ---

func (a *TelegoAdapter) mapReplyMarkup(rm domain.ReplyMarkup) telego.ReplyMarkup {
	switch v := rm.(type) {
	case domain.InlineKeyboardMarkup:
		var inlineRows [][]telego.InlineKeyboardButton
		for _, row := range v.InlineKeyboard {
			var inlineRow []telego.InlineKeyboardButton
			for _, btn := range row {
				tBtn := telego.InlineKeyboardButton{Text: btn.Text}

				// В telego эти поля являются string, а не *string
				if btn.URL != "" {
					tBtn.URL = btn.URL
				} else if btn.Callback != "" {
					tBtn.CallbackData = btn.Callback
				} else if btn.WebApp != nil {
					tBtn.WebApp = &telego.WebAppInfo{URL: btn.WebApp.URL}
				}
				inlineRow = append(inlineRow, tBtn)
			}
			inlineRows = append(inlineRows, inlineRow)
		}
		// Возвращаем указатель, так как интерфейс telego.ReplyMarkup требует pointer receiver
		return &telego.InlineKeyboardMarkup{InlineKeyboard: inlineRows}

	case domain.ReplyKeyboardMarkup:
		var kbRows [][]telego.KeyboardButton
		for _, row := range v.Keyboard {
			var kbRow []telego.KeyboardButton
			for _, btn := range row {
				kbRow = append(kbRow, telego.KeyboardButton{Text: btn.Text})
			}
			kbRows = append(kbRows, kbRow)
		}
		// В telego эти поля являются обычными bool, а не *bool
		return &telego.ReplyKeyboardMarkup{
			Keyboard:        kbRows,
			ResizeKeyboard:  v.ResizeKeyboard,
			OneTimeKeyboard: v.OneTimeKeyboard,
		}
	}
	return nil
}
