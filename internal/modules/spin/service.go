package spin

import (
	"context"
	"crypto/rand"
	"fmt"
	"lottery-bot/internal/domain"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type Service struct {
	repo     *Repository
	rdb      *redis.Client
	notifier SpinsDepletedNotifier // <-- ДОБАВИТЬ
}

func NewService(repo *Repository, rdb *redis.Client, notifier SpinsDepletedNotifier) *Service {
	return &Service{repo: repo, rdb: rdb, notifier: notifier}
}

// SpinsDepletedNotifier определяет контракт для уведомления об исчерпании попыток
type SpinsDepletedNotifier interface {
	OnSpinsDepleted(ctx context.Context, lotteryID uuid.UUID) error
}

type SpinResponse struct {
	SpinID      int64   `json:"spin_id"`
	TargetAngle float64 `json:"target_angle"`
	PrizeName   string  `json:"prize_name"`
	IsFreeSpin  bool    `json:"is_free_spin"`
	SpinsLeft   int     `json:"spins_left"`
}

func (s *Service) DoSpin(ctx context.Context, lotteryID uuid.UUID, receiverTelegramID int64) (*SpinResponse, error) {
	// 1. Redis-блокировка (защита от параллельных спинов)
	lockKey := fmt.Sprintf("spin_lock:%s", lotteryID.String())
	ok, err := s.rdb.SetNX(ctx, lockKey, 1, 10*time.Second).Result()
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("лотерея уже обрабатывается, попробуйте через секунду")
	}
	defer s.rdb.Del(ctx, lockKey)

	// 2. Загружаем лотерею и проверяем права
	lottery, err := s.repo.GetLotteryForSpin(ctx, lotteryID, receiverTelegramID)
	if err != nil {
		return nil, err
	}

	// 3. Загружаем сектора
	sectors, err := s.repo.GetSectors(ctx, lotteryID)
	if err != nil {
		return nil, err
	}
	if len(sectors) == 0 {
		return nil, fmt.Errorf("no sectors found")
	}

	// 4. Выбираем случайный сектор (crypto/rand)
	sectorIdx, err := cryptoRandInt(len(sectors))
	if err != nil {
		return nil, err
	}
	sector := sectors[sectorIdx]

	// 5. Вычисляем угол (используем sectors_count из самой лотереи)
	targetAngle := calculateTargetAngle(sector.Position, lottery.SectorsCount)

	// 6. Получаем номер спина
	spinNumber, err := s.repo.GetNextSpinNumber(ctx, lotteryID)
	if err != nil {
		return nil, err
	}

	// 7. Сохраняем результат
	spin := &domain.SpinResult{
		LotteryID:   lotteryID,
		SpinNumber:  spinNumber,
		SectorID:    sector.ID,
		PrizeName:   sector.PrizeName,
		IsFreeSpin:  sector.IsFreeSpin,
		TargetAngle: targetAngle,
	}

	// Уменьшаем spins_left ТОЛЬКО если это не free_spin
	if err := s.repo.SaveSpin(ctx, spin, !sector.IsFreeSpin); err != nil {
		return nil, err
	}

	// 8. Получаем актуальное количество попыток
	spinsLeft, err := s.repo.GetSpinsLeft(ctx, lotteryID)
	if err != nil {
		return nil, err
	}

	// 9. Если попытки закончились, уведомляем (асинхронно или синхронно, здесь синхронно для простоты)
	if spinsLeft == 0 && s.notifier != nil {
		// Игнорируем ошибку уведомления, чтобы не ломать основной флоу спина, но логируем её
		if err := s.notifier.OnSpinsDepleted(ctx, lotteryID); err != nil {
			// log error, but don't fail the spin
		}
	}

	return &SpinResponse{
		SpinID:      spin.ID,
		TargetAngle: targetAngle,
		PrizeName:   sector.PrizeName,
		IsFreeSpin:  sector.IsFreeSpin,
		SpinsLeft:   spinsLeft,
	}, nil
}

func (s *Service) ConfirmSpin(ctx context.Context, spinID int64, landedSectorID int64) error {
	spin, err := s.repo.GetSpinByID(ctx, spinID)
	if err != nil {
		return err
	}
	if spin.Confirmed {
		return nil // уже подтверждено
	}
	// Сверяем сектор, который "приземлился" на фронте, с тем, что сгенерировал бэкенд
	if spin.SectorID != landedSectorID {
		return fmt.Errorf("mismatch: backend sector %d, frontend sector %d", spin.SectorID, landedSectorID)
	}

	// <-- ДОБАВЛЕНО: если это был реальный подарок, заменяем его на "Крути ещё раз"
	if !spin.IsFreeSpin {
		if err := s.repo.MarkSectorAsFreeSpin(ctx, spin.SectorID); err != nil {
			return err
		}
	}

	return s.repo.ConfirmSpin(ctx, spinID)
}

// calculateTargetAngle вычисляет угол, на который должно повернуться колесо,
// чтобы стрелка (сверху, на 0°) указывала на нужный сектор.
func calculateTargetAngle(position int, sectorsCount int) float64 {
	sectorAngle := 360.0 / float64(sectorsCount)
	// Центр сектора (позиция 1 = первый сектор, угол 0..sectorAngle)
	centerOfSector := float64(position-1)*sectorAngle + sectorAngle/2.0

	// Чтобы стрелка (вверху) указала на сектор, колесо должно повернуться на:
	baseAngle := 360.0 - centerOfSector

	// Добавляем несколько полных оборотов для красоты (5-8 оборотов)
	fullRotations := 5 + randInt(4) // 5..8
	baseAngle += 360.0 * float64(fullRotations)

	// Небольшой jitter для естественности (±20% от ширины сектора)
	jitter := (randFloat() - 0.5) * sectorAngle * 0.4
	baseAngle += jitter

	return baseAngle
}

// cryptoRandInt возвращает криптографически случайное число от 0 до max-1
func cryptoRandInt(max int) (int, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0, err
	}
	return int(n.Int64()), nil
}

// randInt — для полных оборотов (не критично к криптографии)
func randInt(max int) int {
	n, _ := rand.Int(rand.Reader, big.NewInt(int64(max+1)))
	return int(n.Int64())
}

// randFloat — случайное число от 0 до 1
func randFloat() float64 {
	n, _ := rand.Int(rand.Reader, big.NewInt(10000))
	return float64(n.Int64()) / 10000.0
}
