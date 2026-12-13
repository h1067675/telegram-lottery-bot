package notification

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"lottery-bot/internal/domain"

	"github.com/google/uuid"
)

type LotteryCompletionChecker interface {
	CheckAndComplete(ctx context.Context, lotteryID uuid.UUID) error
}

type Service struct {
	repo       *Repository
	bot        domain.TelegramBot
	log        *slog.Logger
	completion LotteryCompletionChecker
}

func NewService(repo *Repository, bot domain.TelegramBot, log *slog.Logger, completion LotteryCompletionChecker) *Service {
	return &Service{repo: repo, bot: bot, log: log, completion: completion}
}

func (s *Service) OnSpinsDepleted(ctx context.Context, lotteryID uuid.UUID) error {
	summary, err := s.repo.GetLotterySummary(ctx, lotteryID)
	if err != nil {
		return err
	}
	if summary.FinalNotifSent {
		return nil
	}

	prizes, err := s.repo.GetWonPrizesDetails(ctx, lotteryID)
	if err != nil {
		return err
	}

	var text strings.Builder
	text.WriteString(fmt.Sprintf("🎉 Лотерея #%s завершена!\n\n", summary.DeepLinkToken))
	text.WriteString(fmt.Sprintf("Все %d попыток использованы. Вот что выиграл получатель:\n\n", summary.TotalSpins))

	if len(prizes) == 0 {
		text.WriteString("🔄 Только 'Крути ещё раз'\n\n")
	} else {
		for _, p := range prizes {
			statusIcon := "⏳ Ожидает"
			if p.FulfillmentStatus != nil {
				switch *p.FulfillmentStatus {
				case domain.FulfillmentConfirmed, domain.FulfillmentAutoConfirmed:
					statusIcon = "✅ Исполнено"
				case domain.FulfillmentDeclined:
					statusIcon = "❌ Отклонено"
				case domain.FulfillmentPending:
					statusIcon = "📨 Запрошено"
				}
			}
			text.WriteString(fmt.Sprintf("• %s (спин #%d) — %s\n", p.PrizeName, p.SpinNumber, statusIcon))
		}
	}

	text.WriteString("\nВы можете запросить исполнение подарков в разделе '🎁 Подаренные лотереи'.")

	req := &domain.SendMessageRequest{
		ChatID:    summary.CreatorTelegramID,
		Text:      text.String(),
		ParseMode: "Markdown",
	}
	if _, err := s.bot.SendMessage(ctx, req); err != nil {
		s.log.Error("failed to send final notification", "error", err, "lottery_id", lotteryID)
		return err
	}

	if err := s.repo.MarkFinalNotificationSent(ctx, lotteryID); err != nil {
		return err
	}

	if s.completion != nil {
		return s.completion.CheckAndComplete(ctx, lotteryID)
	}
	return nil
}

// 🚀 НОВОЕ: Уведомляет создателя лотереи, что получатель отметил подарок как исполненный
func (s *Service) NotifyCreatorAboutReceiverConfirmation(ctx context.Context, lotteryID uuid.UUID, prizeName string, spinNumber int) error {
	summary, err := s.repo.GetLotterySummary(ctx, lotteryID)
	if err != nil {
		s.log.Error("failed to get lottery summary for receiver confirmation", "error", err)
		return err
	}

	text := fmt.Sprintf(
		"✅ <b>Подарок отмечен как исполненный!</b>\n\n"+
			"🎁 %s (спин #%d)\n"+
			"Получатель лотереи <b>%s</b> подтвердил, что подарок исполнен.\n\n"+
			"Поздравляем с успешным завершением приза!",
		prizeName,
		spinNumber,
		summary.DeepLinkToken,
	)

	req := &domain.SendMessageRequest{
		ChatID:    summary.CreatorTelegramID,
		Text:      text,
		ParseMode: "HTML",
	}

	if _, err := s.bot.SendMessage(ctx, req); err != nil {
		s.log.Error("failed to notify creator about receiver confirmation", "error", err, "lottery_id", lotteryID)
		return err
	}

	s.log.Info("creator notified about receiver confirmation",
		"lottery_id", lotteryID,
		"creator_id", summary.CreatorTelegramID,
		"prize", prizeName,
	)
	return nil
}

func (s *Service) CheckAndComplete(ctx context.Context, lotteryID uuid.UUID) error {
	summary, err := s.repo.GetLotterySummary(ctx, lotteryID)
	if err != nil {
		return err
	}
	if summary.Status == domain.StatusCompleted {
		return nil
	}
	if summary.SpinsLeft > 0 {
		return nil
	}

	hasPending, err := s.repo.HasPendingFulfillments(ctx, lotteryID)
	if err != nil {
		return err
	}
	if hasPending {
		return nil
	}

	if err := s.repo.MarkLotteryCompleted(ctx, lotteryID); err != nil {
		return err
	}
	s.log.Info("lottery marked as completed", "lottery_id", lotteryID)
	return nil
}
