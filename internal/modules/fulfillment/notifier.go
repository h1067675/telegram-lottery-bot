package fulfillment

import (
	"context"
	"fmt"
	"log/slog"

	"lottery-bot/internal/domain"
)

type TelegramNotifier struct {
	bot domain.TelegramBot
	log *slog.Logger
}

func NewTelegramNotifier(bot domain.TelegramBot, log *slog.Logger) *TelegramNotifier {
	return &TelegramNotifier{bot: bot, log: log}
}

func (n *TelegramNotifier) NotifyReceiver(ctx context.Context, receiverTelegramID int64, creatorUsername string, prizeName string, requestID int64) error {
	text := fmt.Sprintf(
		"🎁 @%s хочет исполнить подарок:\n\n<b>%s</b>\n\nПодтверждаете исполнение?",
		creatorUsername, prizeName,
	)

	req := &domain.SendMessageRequest{
		ChatID:    receiverTelegramID,
		Text:      text,
		ParseMode: "HTML",
		ReplyMarkup: domain.NewInlineKeyboardMarkup(
			[]domain.InlineKeyboardButton{
				domain.NewInlineKeyboardButtonCallback("✅ Подтвердить", fmt.Sprintf("fulfill_confirm:%d", requestID)),
				domain.NewInlineKeyboardButtonCallback("❌ Отклонить", fmt.Sprintf("fulfill_decline:%d", requestID)),
			},
		),
	}

	_, err := n.bot.SendMessage(ctx, req)
	return err
}

func (n *TelegramNotifier) NotifyAutoConfirmed(ctx context.Context, creatorTelegramID, receiverTelegramID int64, prizeName string) error {
	// Уведомление создателю
	textCreator := fmt.Sprintf("✅ Подарок <b>%s</b> автоматически отмечен как исполненный (получатель не ответил в течение 24 часов).", prizeName)
	reqCreator := &domain.SendMessageRequest{
		ChatID:    creatorTelegramID,
		Text:      textCreator,
		ParseMode: "HTML",
	}
	n.bot.SendMessage(ctx, reqCreator)

	// Уведомление получателю
	textReceiver := fmt.Sprintf("ℹ️ Подарок <b>%s</b> автоматически отмечен как исполненный.", prizeName)
	reqReceiver := &domain.SendMessageRequest{
		ChatID:    receiverTelegramID,
		Text:      textReceiver,
		ParseMode: "HTML",
	}
	n.bot.SendMessage(ctx, reqReceiver)

	return nil
}
