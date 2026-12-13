package bot

import (
	"context"
	"log/slog"
	"strings"

	"lottery-bot/internal/domain"
	"lottery-bot/internal/modules/fulfillment"
	"lottery-bot/internal/modules/lottery"
	"lottery-bot/internal/modules/user"

	telego "github.com/mymmrac/telego"
)

type Bot struct {
	telegramBot    domain.TelegramBot
	telegoBot      *telego.Bot
	userHandler    *user.Handler
	lotteryHandler *lottery.Handler
	fulfillHandler *fulfillment.Handler
	log            *slog.Logger
}

func New(adapter domain.TelegramBot, telegoBot *telego.Bot, userHandler *user.Handler, lotteryHandler *lottery.Handler, fulfillHandler *fulfillment.Handler, log *slog.Logger) *Bot {
	return &Bot{
		telegramBot:    adapter,
		telegoBot:      telegoBot,
		userHandler:    userHandler,
		lotteryHandler: lotteryHandler,
		fulfillHandler: fulfillHandler,
		log:            log,
	}
}

func (b *Bot) Start(ctx context.Context) {
	params := &telego.GetUpdatesParams{
		Timeout: 60,
	}
	updates, err := b.telegoBot.UpdatesViaLongPolling(ctx, params)
	if err != nil {
		b.log.Error("failed to start long polling", "error", err)
		return
	}
	for {
		select {
		case <-ctx.Done():
			b.log.Info("stopping telegram bot")
			return
		case update, ok := <-updates:
			if !ok {
				return
			}
			if update.Message != nil {
				b.handleMessage(ctx, update.Message)
			} else if update.CallbackQuery != nil {
				b.handleCallback(ctx, update.CallbackQuery)
			}
		}
	}
}

func (b *Bot) handleMessage(ctx context.Context, tgMsg *telego.Message) {
	domainMsg := &domain.Message{
		MessageID: tgMsg.MessageID,
		ChatID:    tgMsg.Chat.ID,
		Text:      tgMsg.Text,
		IsCommand: strings.HasPrefix(tgMsg.Text, "/"),
	}

	if tgMsg.From.ID != 0 {
		domainMsg.From = &domain.User{
			ID:        tgMsg.From.ID,
			Username:  tgMsg.From.Username,
			FirstName: tgMsg.From.FirstName,
		}
	}

	var response *domain.SendMessageRequest
	switch domainMsg.Text {
	case "/start":
		response = b.userHandler.HandleStart(ctx, domainMsg)
	case "📭 Мои лотереи":
		response = b.lotteryHandler.HandleMyLotteries(ctx, domainMsg)
	case "🎁 Подаренные лотереи":
		response = b.lotteryHandler.HandleGiftedLotteries(ctx, domainMsg)
	case "🎡 Создать лотерею":
		response = b.lotteryHandler.HandleCreateStart(ctx, domainMsg)
	default:
		if domainMsg.IsCommand {
			response = b.userHandler.HandleStart(ctx, domainMsg)
		} else {
			response = b.lotteryHandler.HandleCreateInput(ctx, domainMsg)
			if response == nil {
				return
			}
		}
	}

	if response != nil {
		if _, err := b.telegramBot.SendMessage(ctx, response); err != nil {
			b.log.Error("failed to send message", "error", err)
		}
	}
}

func (b *Bot) handleCallback(ctx context.Context, tgCallback *telego.CallbackQuery) {
	domainCallback := &domain.CallbackQuery{
		ID:   tgCallback.ID,
		Data: tgCallback.Data,
	}
	if tgCallback.From.ID != 0 {
		domainCallback.From = &domain.User{ID: tgCallback.From.ID}
	}

	if tgCallback.Message != nil {
		if msg, ok := tgCallback.Message.(*telego.Message); ok {
			domainCallback.Message = &domain.Message{
				MessageID: msg.MessageID,
				ChatID:    msg.Chat.ID,
			}
		}
	}

	var response *domain.SendMessageRequest
	switch {
	case domainCallback.Data == "accept_lottery":
		response = b.userHandler.HandleAcceptLottery(ctx, domainCallback)

	case strings.HasPrefix(domainCallback.Data, "my_prizes:"):
		lotteryID := strings.TrimPrefix(domainCallback.Data, "my_prizes:")
		response = b.lotteryHandler.HandleMyPrizes(ctx, domainCallback, lotteryID)

	case strings.HasPrefix(domainCallback.Data, "receiver_confirm:"):
		spinID := strings.TrimPrefix(domainCallback.Data, "receiver_confirm:")
		response = b.lotteryHandler.HandleReceiverConfirm(ctx, domainCallback, spinID)

	case strings.HasPrefix(domainCallback.Data, "receiver_confirmed:"):
		spinID := strings.TrimPrefix(domainCallback.Data, "receiver_confirmed:")
		response = b.lotteryHandler.HandleReceiverConfirmed(ctx, domainCallback, spinID)

	case strings.HasPrefix(domainCallback.Data, "receiver_cancel:"):
		response = &domain.SendMessageRequest{
			ChatID: domainCallback.Message.ChatID,
			Text:   "❌ Отменено.",
		}

	case strings.HasPrefix(domainCallback.Data, "gifted_lottery:"):
		lotteryID := strings.TrimPrefix(domainCallback.Data, "gifted_lottery:")
		response = b.lotteryHandler.HandleGiftedLotteryDetails(ctx, domainCallback, lotteryID)

	case strings.HasPrefix(domainCallback.Data, "fulfill_request:"):
		if spinID, ok := fulfillment.ParseRequestCallback(domainCallback.Data); ok {
			response = b.fulfillHandler.RequestFulfillmentFromCreator(ctx, domainCallback, spinID)
		}

	case strings.HasPrefix(domainCallback.Data, "fulfill_confirm:") || strings.HasPrefix(domainCallback.Data, "fulfill_decline:"):
		action, requestID, ok := fulfillment.ParseCallbackData(domainCallback.Data)
		if ok {
			switch action {
			case "confirm":
				response = b.fulfillHandler.HandleConfirm(ctx, domainCallback, requestID)
			case "decline":
				response = b.fulfillHandler.HandleDecline(ctx, domainCallback, requestID)
			}
		}
	}

	if response != nil {
		if _, err := b.telegramBot.SendMessage(ctx, response); err != nil {
			b.log.Error("failed to send callback message", "error", err)
		}
	}
	err := b.telegramBot.AnswerCallbackQuery(ctx, &domain.AnswerCallbackRequest{
		CallbackID: domainCallback.ID,
		Text:       "OK",
	})
	if err != nil {
		b.log.Error("failed to answer callback", "error", err)
	}
}
