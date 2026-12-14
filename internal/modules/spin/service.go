package spin

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"lottery-bot/internal/domain"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

var ErrFulfillmentLimitReached = errors.New("достигнут лимит активных подарков. Дождитесь исполнения хотя бы одного")

type Service struct {
	repo     *Repository
	rdb      *redis.Client
	notifier SpinsDepletedNotifier
}

func NewService(repo *Repository, rdb *redis.Client, notifier SpinsDepletedNotifier) *Service {
	return &Service{repo: repo, rdb: rdb, notifier: notifier}
}

// SpinsDepletedNotifier определяет контракт для уведомления об исчерпании попыток
type SpinsDepletedNotifier interface {
	OnSpinsDepleted(ctx context.Context, lotteryID uuid.UUID) error
}

// 🚀 ДОБАВЛЕНО: SectorID в ответ, чтобы фронтенд точно знал, на каком секторе остановиться
type SpinResponse struct {
	SpinID       int64   `json:"spin_id"`
	SectorID     int64   `json:"sector_id"` // <-- ДОБАВЛЕНО
	TargetAngle  float64 `json:"target_angle"`
	PrizeName    string  `json:"prize_name"`
	IsFreeSpin   bool    `json:"is_free_spin"`
	SpinsLeft    int     `json:"spins_left"`
	AlreadyWon   bool    `json:"already_won"`
	LimitReached bool    `json:"limit_reached"`
}

func (s *Service) DoSpin(ctx context.Context, lotteryID uuid.UUID, receiverTelegramID int64) (SpinResponse, error) {
	// 1. Redis-блокировка
	lockKey := fmt.Sprintf("spin_lock:%s", lotteryID.String())
	ok, err := s.rdb.SetNX(ctx, lockKey, 1, 10*time.Second).Result()
	if err != nil {
		return SpinResponse{}, err
	}
	if !ok {
		return SpinResponse{}, fmt.Errorf("лотерея уже обрабатывается, попробуйте через секунду")
	}
	defer s.rdb.Del(ctx, lockKey)

	// 2. Загружаем лотерею
	lottery, err := s.repo.GetLotteryForSpin(ctx, lotteryID, receiverTelegramID)
	if err != nil {
		return SpinResponse{}, err
	}

	// 3. Проверка лимита активных подарков
	if lottery.MaxWinsPerDay > 0 {
		activeFulfillments, err := s.repo.CountActiveFulfillments(ctx, lotteryID)
		if err != nil {
			return SpinResponse{}, err
		}
		if activeFulfillments >= lottery.MaxWinsPerDay {
			return SpinResponse{
				LimitReached: true,
			}, ErrFulfillmentLimitReached
		}
	}

	// 4. Загружаем сектора
	sectors, err := s.repo.GetSectors(ctx, lotteryID)
	if err != nil {
		return SpinResponse{}, err
	}
	if len(sectors) == 0 {
		return SpinResponse{}, fmt.Errorf("no sectors found")
	}

	// 4. Выбираем случайный сектор
	sectorIdx, err := cryptoRandInt(len(sectors))
	if err != nil {
		return SpinResponse{}, err
	}
	sector := sectors[sectorIdx]

	// 🚀 НОВОЕ: Проверяем, был ли этот сектор уже выигран
	alreadyWon := sector.WonAt != nil

	// 5. Вычисляем угол
	targetAngle := calculateTargetAngle(sector.Position, lottery.SectorsCount)

	// 6. Получаем номер спина
	spinNumber, err := s.repo.GetNextSpinNumber(ctx, lotteryID)
	if err != nil {
		return SpinResponse{}, err
	}

	// 7. Сохраняем результат
	spin := &domain.SpinResult{
		LotteryID:   lotteryID,
		SpinNumber:  spinNumber,
		SectorID:    sector.ID,
		PrizeName:   sector.PrizeName,
		IsFreeSpin:  sector.IsFreeSpin || alreadyWon, // Если уже выигран, считаем free spin
		TargetAngle: targetAngle,
	}

	// Уменьшаем spins_left ТОЛЬКО если это не free spin и не уже выигран
	if err := s.repo.SaveSpin(ctx, spin, !sector.IsFreeSpin && !alreadyWon); err != nil {
		return SpinResponse{}, err
	}

	// 8. Получаем актуальное количество попыток
	spinsLeft, err := s.repo.GetSpinsLeft(ctx, lotteryID)
	if err != nil {
		return SpinResponse{}, err
	}

	// 9. Уведомление
	if spinsLeft == 0 && s.notifier != nil {
		if err := s.notifier.OnSpinsDepleted(ctx, lotteryID); err != nil {
			// log error
		}
	}

	return SpinResponse{
		SpinID:       spin.ID,
		SectorID:     sector.ID,
		TargetAngle:  targetAngle,
		PrizeName:    sector.PrizeName,
		IsFreeSpin:   sector.IsFreeSpin || alreadyWon,
		AlreadyWon:   alreadyWon,
		SpinsLeft:    spinsLeft,
		LimitReached: false,
	}, nil
}

func (s *Service) ConfirmSpin(ctx context.Context, spinID int64, landedSectorID int64) error {
	spin, err := s.repo.GetSpinByID(ctx, spinID)
	if err != nil {
		return err
	}
	if spin.Confirmed {
		return nil
	}
	if spin.SectorID != landedSectorID {
		return fmt.Errorf("mismatch: backend sector %d, frontend sector %d", spin.SectorID, landedSectorID)
	}

	// 🚀 НОВОЕ: Если это был реальный подарок и он ещё не был выигран, помечаем как выигранный
	if !spin.IsFreeSpin && spin.WonAt == nil {
		if err := s.repo.MarkSectorAsWon(ctx, spin.SectorID); err != nil {
			return err
		}
	}

	return s.repo.ConfirmSpin(ctx, spinID)
}

// calculateTargetAngle вычисляет угол, на который должно повернуться колесо
func calculateTargetAngle(position int, sectorsCount int) float64 {
	sectorAngle := 360.0 / float64(sectorsCount)
	centerOfSector := float64(position-1)*sectorAngle + sectorAngle/2.0
	baseAngle := 360.0 - centerOfSector
	fullRotations := 5 + randInt(4)
	baseAngle += 360.0 * float64(fullRotations)
	jitter := (randFloat() - 0.5) * sectorAngle * 0.4
	baseAngle += jitter
	return baseAngle
}

func cryptoRandInt(max int) (int, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0, err
	}
	return int(n.Int64()), nil
}

func randInt(max int) int {
	n, _ := rand.Int(rand.Reader, big.NewInt(int64(max+1)))
	return int(n.Int64())
}

func randFloat() float64 {
	n, _ := rand.Int(rand.Reader, big.NewInt(10000))
	return float64(n.Int64()) / 10000.0
}
