package fulfillment

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"lottery-bot/internal/domain"

	"github.com/google/uuid"
)

type SpinRepository interface {
	GetLotteryIDBySpinID(ctx context.Context, spinID int64) (uuid.UUID, error)
}

type Notifier interface {
	NotifyReceiver(ctx context.Context, receiverTelegramID int64, creatorUsername string, prizeName string, requestID int64) error
	NotifyAutoConfirmed(ctx context.Context, creatorTelegramID, receiverTelegramID int64, prizeName string) error
}

type LotteryCompletionChecker interface {
	CheckAndComplete(ctx context.Context, lotteryID uuid.UUID) error
}

type Service struct {
	repo       *Repository
	spinRepo   SpinRepository
	notifier   Notifier
	completion LotteryCompletionChecker
	log        *slog.Logger // <-- ДОБАВИТЬ
}

func NewService(repo *Repository, spinRepo SpinRepository, notifier Notifier, completion LotteryCompletionChecker, log *slog.Logger) *Service {
	return &Service{repo: repo, spinRepo: spinRepo, notifier: notifier, completion: completion, log: log}
}

func (s *Service) RequestFulfillment(ctx context.Context, creatorTelegramID int64, spinResultID int64) error {
	// 1. Проверяем, нет ли уже активного запроса
	exists, err := s.repo.HasPendingOrConfirmedRequest(ctx, spinResultID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("на этот подарок уже есть активный запрос")
	}

	// 2. Получаем lottery_id через интерфейс spinRepo (правильный путь!)
	lotteryID, err := s.spinRepo.GetLotteryIDBySpinID(ctx, spinResultID)
	if err != nil {
		return fmt.Errorf("не удалось найти лотерею по спину: %w", err)
	}

	// 3. Вычисляем время автоподтверждения (24 часа от текущего момента)
	autoConfirmAt := time.Now().Add(24 * time.Hour)

	// 4. Создаём запрос с явным указанием времени
	req, err := s.repo.Create(ctx, spinResultID, lotteryID, autoConfirmAt)
	if err != nil {
		return err
	}

	// 4. Получаем данные для уведомления
	receiverTgID, err := s.repo.GetReceiverTelegramID(ctx, lotteryID)
	if err != nil {
		return err
	}
	prizeName, err := s.repo.GetPrizeNameBySpinID(ctx, spinResultID)
	if err != nil {
		return err
	}
	creatorUsername := fmt.Sprintf("ID:%d", creatorTelegramID)

	// 5. Отправляем уведомление получателю
	if err := s.notifier.NotifyReceiver(ctx, receiverTgID, creatorUsername, prizeName, req.ID); err != nil {
		return err
	}

	return nil
}

func (s *Service) Confirm(ctx context.Context, requestID int64, receiverTelegramID int64) error {
	req, err := s.repo.GetByID(ctx, requestID)
	if err != nil {
		return err
	}
	if req.Status != domain.FulfillmentPending {
		return fmt.Errorf("запрос уже обработан")
	}

	// Проверяем, что подтверждает именно получатель
	receiverTgID, err := s.repo.GetReceiverTelegramID(ctx, req.LotteryID)
	if err != nil {
		return err
	}
	if receiverTgID != receiverTelegramID {
		return fmt.Errorf("вы не являетесь получателем этой лотереи")
	}

	if err := s.repo.UpdateStatus(ctx, requestID, domain.FulfillmentConfirmed); err != nil {
		return err
	}

	// Уведомляем создателя
	creatorTgID, _ := s.repo.GetCreatorTelegramID(ctx, req.LotteryID)
	prizeName, _ := s.repo.GetPrizeNameBySpinID(ctx, req.SpinResultID)
	s.notifier.NotifyAutoConfirmed(ctx, creatorTgID, receiverTgID, prizeName)

	if err := s.completion.CheckAndComplete(ctx, req.LotteryID); err != nil {
		s.log.Error("failed to check lottery completion", "error", err)
	}
	return nil
}

func (s *Service) Decline(ctx context.Context, requestID int64, receiverTelegramID int64) error {
	req, err := s.repo.GetByID(ctx, requestID)
	if err != nil {
		return err
	}
	if req.Status != domain.FulfillmentPending {
		return fmt.Errorf("запрос уже обработан")
	}

	receiverTgID, err := s.repo.GetReceiverTelegramID(ctx, req.LotteryID)
	if err != nil {
		return err
	}
	if receiverTgID != receiverTelegramID {
		return fmt.Errorf("вы не являетесь получателем этой лотереи")
	}

	if err := s.completion.CheckAndComplete(ctx, req.LotteryID); err != nil {
		s.log.Error("failed to check lottery completion", "error", err)
	}
	return nil
}

// AutoConfirmExpired выполняется scheduler'ом
func (s *Service) AutoConfirmExpired(ctx context.Context) (int, error) {
	reqs, err := s.repo.FindExpiredPending(ctx)
	if err != nil {
		return 0, err
	}

	count := 0
	for _, req := range reqs {
		if err := s.repo.UpdateStatus(ctx, req.ID, domain.FulfillmentAutoConfirmed); err != nil {
			continue
		}
		count++

		creatorTgID, _ := s.repo.GetCreatorTelegramID(ctx, req.LotteryID)
		receiverTgID, _ := s.repo.GetReceiverTelegramID(ctx, req.LotteryID)
		prizeName, _ := s.repo.GetPrizeNameBySpinID(ctx, req.SpinResultID)
		s.notifier.NotifyAutoConfirmed(ctx, creatorTgID, receiverTgID, prizeName)

		if err := s.completion.CheckAndComplete(ctx, req.LotteryID); err != nil {
			s.log.Error("failed to check lottery completion", "error", err)
		}
	}

	return count, nil
}

func (s *Service) getLotteryIDBySpin(ctx context.Context, spinResultID int64) (uuid.UUID, error) {
	// Используем репозиторий spin для получения lottery_id
	// Добавим простой SQL-запрос прямо здесь для краткости
	var lotteryID uuid.UUID
	err := s.repo.db.QueryRow(ctx, `SELECT lottery_id FROM spin_results WHERE id = $1`, spinResultID).Scan(&lotteryID)
	return lotteryID, err
}
