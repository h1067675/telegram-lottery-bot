package fulfillment

import (
	"context"
	"fmt"
	"log/slog"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type TelegramNotifier struct {
	bot *tgbotapi.BotAPI
	log *slog.Logger
}

func NewTelegramNotifier(bot *tgbotapi.BotAPI, log *slog.Logger) *TelegramNotifier {
	return &TelegramNotifier{bot: bot, log: log}
}

func (n *TelegramNotifier) NotifyReceiver(ctx context.Context, receiverTelegramID int64, creatorUsername string, prizeName string, requestID int64) error {
	text := fmt.Sprintf(
		"🎁 @%s хочет исполнить подарок:\n\n<b>%s</b>\n\nПодтверждаете исполнение?",
		creatorUsername, prizeName,
	)

	msg := tgbotapi.NewMessage(receiverTelegramID, text)
	msg.ParseMode = "HTML"
	msg.ReplyMarkup = tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("✅ Подтвердить", fmt.Sprintf("fulfill_confirm:%d", requestID)),
			tgbotapi.NewInlineKeyboardButtonData("❌ Отклонить", fmt.Sprintf("fulfill_decline:%d", requestID)),
		),
	)

	_, err := n.bot.Send(msg)
	return err
}

func (n *TelegramNotifier) NotifyAutoConfirmed(ctx context.Context, creatorTelegramID, receiverTelegramID int64, prizeName string) error {
	// Уведомление создателю
	textCreator := fmt.Sprintf("✅ Подарок <b>%s</b> автоматически отмечен как исполненный (получатель не ответил в течение 24 часов).", prizeName)
	msgCreator := tgbotapi.NewMessage(creatorTelegramID, textCreator)
	msgCreator.ParseMode = "HTML"
	n.bot.Send(msgCreator)

	// Уведомление получателю
	textReceiver := fmt.Sprintf("ℹ️ Подарок <b>%s</b> автоматически отмечен как исполненный.", prizeName)
	msgReceiver := tgbotapi.NewMessage(receiverTelegramID, textReceiver)
	msgReceiver.ParseMode = "HTML"
	n.bot.Send(msgReceiver)

	return nil
}
