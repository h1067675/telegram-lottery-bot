package bot

import (
	"context"
	"log/slog"
	"strings"

	"lottery-bot/internal/modules/fulfillment"
	"lottery-bot/internal/modules/lottery"
	"lottery-bot/internal/modules/user"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Bot struct {
	api            *tgbotapi.BotAPI
	userHandler    *user.Handler
	lotteryHandler *lottery.Handler
	fulfillHandler *fulfillment.Handler
	log            *slog.Logger
}

func New(token string, userHandler *user.Handler, lotteryHandler *lottery.Handler, fulfillHandler *fulfillment.Handler, log *slog.Logger) (*Bot, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}
	log.Info("telegram bot authorized", "username", bot.Self.UserName)
	return &Bot{
		api: bot, userHandler: userHandler,
		lotteryHandler: lotteryHandler, fulfillHandler: fulfillHandler,
		log: log,
	}, nil
}

func NewWithAPI(token string, api *tgbotapi.BotAPI, userHandler *user.Handler, lotteryHandler *lottery.Handler, fulfillHandler *fulfillment.Handler, log *slog.Logger) (*Bot, error) {
	return &Bot{
		api: api, userHandler: userHandler,
		lotteryHandler: lotteryHandler, fulfillHandler: fulfillHandler,
		log: log,
	}, nil
}

func (b *Bot) Start(ctx context.Context) {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	for {
		select {
		case <-ctx.Done():
			b.log.Info("stopping telegram bot")
			return
		case update := <-updates:
			if update.Message != nil {
				b.handleMessage(ctx, update.Message)
			} else if update.CallbackQuery != nil {
				b.handleCallback(ctx, update.CallbackQuery)
			}
		}
	}
}

func (b *Bot) handleMessage(ctx context.Context, msg *tgbotapi.Message) {
	var response tgbotapi.Chattable

	switch msg.Text {
	case "/start":
		response = b.userHandler.HandleStart(ctx, msg)
	case "📭 Мои лотереи":
		response = b.lotteryHandler.HandleMyLotteries(ctx, msg) // <-- STAGE 3
	case "🎁 Подаренные лотереи":
		response = b.lotteryHandler.HandleGiftedLotteries(ctx, msg) // <-- STAGE 3
	case "🎡 Создать лотерею":
		response = b.lotteryHandler.HandleCreateStart(ctx, msg) // <-- STAGE 3
	default:
		if msg.IsCommand() {
			response = b.userHandler.HandleStart(ctx, msg)
		} else {
			// Если пользователь в процессе создания лотереи, передаем ввод в lotteryHandler
			response = b.lotteryHandler.HandleCreateInput(ctx, msg) // <-- STAGE 3
			if response == nil {
				return // Игнорируем обычные сообщения, если не в FSM
			}
		}
	}

	if response != nil {
		if _, err := b.api.Send(response); err != nil {
			b.log.Error("failed to send message", "error", err)
		}
	}
}

func (b *Bot) handleCallback(ctx context.Context, callback *tgbotapi.CallbackQuery) {
	var response tgbotapi.Chattable

	switch {
	case callback.Data == "accept_lottery":
		response = b.userHandler.HandleAcceptLottery(ctx, callback)

	case strings.HasPrefix(callback.Data, "gifted_lottery:"):
		lotteryID := strings.TrimPrefix(callback.Data, "gifted_lottery:")
		response = b.lotteryHandler.HandleGiftedLotteryDetails(ctx, callback, lotteryID)

	case strings.HasPrefix(callback.Data, "fulfill_request:"):
		if spinID, ok := fulfillment.ParseRequestCallback(callback.Data); ok {
			response = b.fulfillHandler.RequestFulfillmentFromCreator(ctx, callback, spinID)
		}

	case strings.HasPrefix(callback.Data, "fulfill_confirm:") || strings.HasPrefix(callback.Data, "fulfill_decline:"):
		action, requestID, ok := fulfillment.ParseCallbackData(callback.Data)
		if ok {
			if action == "confirm" {
				response = b.fulfillHandler.HandleConfirm(ctx, callback, requestID)
			} else if action == "decline" {
				response = b.fulfillHandler.HandleDecline(ctx, callback, requestID)
			}
		}
	}

	if response != nil {
		if _, err := b.api.Send(response); err != nil {
			b.log.Error("failed to send callback message", "error", err)
		}
	}

	answer := tgbotapi.NewCallback(callback.ID, "OK")
	if _, err := b.api.Request(answer); err != nil {
		b.log.Error("failed to answer callback", "error", err)
	}
}
