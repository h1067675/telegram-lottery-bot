package notification

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"lottery-bot/internal/domain"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/google/uuid"
)

// LotteryCompletionChecker определяет контракт для проверки завершения лотереи
type LotteryCompletionChecker interface {
	CheckAndComplete(ctx context.Context, lotteryID uuid.UUID) error
}

type Service struct {
	repo       *Repository
	bot        *tgbotapi.BotAPI
	log        *slog.Logger
	completion LotteryCompletionChecker
}

func NewService(repo *Repository, bot *tgbotapi.BotAPI, log *slog.Logger, completion LotteryCompletionChecker) *Service {
	return &Service{repo: repo, bot: bot, log: log, completion: completion}
}

// OnSpinsDepleted вызывается, когда у лотереи заканчиваются попытки
func (s *Service) OnSpinsDepleted(ctx context.Context, lotteryID uuid.UUID) error {
	summary, err := s.repo.GetLotterySummary(ctx, lotteryID)
	if err != nil {
		return err
	}

	// Отправляем уведомление только один раз
	if summary.FinalNotifSent {
		return nil
	}

	prizes, err := s.repo.GetWonPrizesDetails(ctx, lotteryID)
	if err != nil {
		return err
	}

	// Формируем текст сообщения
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

	msg := tgbotapi.NewMessage(summary.CreatorTelegramID, text.String())
	msg.ParseMode = "Markdown"

	if _, err := s.bot.Send(msg); err != nil {
		s.log.Error("failed to send final notification", "error", err, "lottery_id", lotteryID)
		return err
	}

	// Помечаем, что уведомление отправлено
	if err := s.repo.MarkFinalNotificationSent(ctx, lotteryID); err != nil {
		return err
	}

	// Проверяем, можно ли полностью завершить лотерею
	return s.completion.CheckAndComplete(ctx, lotteryID)
}

// CheckAndComplete проверяет условия завершения и обновляет статус
func (s *Service) CheckAndComplete(ctx context.Context, lotteryID uuid.UUID) error {
	summary, err := s.repo.GetLotterySummary(ctx, lotteryID)
	if err != nil {
		return err
	}

	if summary.Status == domain.StatusCompleted {
		return nil // Уже завершена
	}

	if summary.SpinsLeft > 0 {
		return nil // Ещё есть попытки
	}

	hasPending, err := s.repo.HasPendingFulfillments(ctx, lotteryID)
	if err != nil {
		return err
	}

	if hasPending {
		return nil // Есть незавершенные запросы на исполнение
	}

	// Все условия выполнены: попытки 0 и нет pending/declined запросов
	if err := s.repo.MarkLotteryCompleted(ctx, lotteryID); err != nil {
		return err
	}

	s.log.Info("lottery marked as completed", "lottery_id", lotteryID)
	return nil
}
