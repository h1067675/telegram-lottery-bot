package lottery

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"lottery-bot/internal/domain"
	"math/big"
	"strings"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func generateToken() (string, error) {
	b := make([]byte, 6)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil // 8 символов, URL-safe
}

func (s *Service) Create(ctx context.Context, creatorID int64, name string, sectorsCount int, prizesInput string, totalSpins int, maxWinsPerDay int) (*domain.Lottery, error) {
	// 1. Проверка лимита
	count, err := s.repo.CountActiveToday(ctx, creatorID)
	if err != nil {
		return nil, err
	}
	if count >= 3 {
		return nil, ErrDailyLimit
	}

	// 2. Парсинг подарков
	prizes := splitPrizes(prizesInput)
	if len(prizes) == 0 {
		return nil, fmt.Errorf("необходимо указать хотя бы один подарок")
	}
	if len(prizes) > sectorsCount {
		return nil, fmt.Errorf("количество подарков (%d) не может превышать количество секторов (%d)", len(prizes), sectorsCount)
	}

	// 3. Валидация: количество попыток не должно превышать количество реальных подарков
	if totalSpins > len(prizes) {
		return nil, fmt.Errorf("количество попыток (%d) не может превышать количество реальных подарков (%d)", totalSpins, len(prizes))
	}

	// 4. Валидация: max_wins_per_day > 0 и < total_spins
	if maxWinsPerDay <= 0 {
		return nil, fmt.Errorf("максимальное количество активных подарков должно быть больше 0")
	}
	if maxWinsPerDay >= totalSpins {
		return nil, fmt.Errorf("максимальное количество активных подарков (%d) должно быть меньше количества попыток (%d)", maxWinsPerDay, totalSpins)
	}

	// 5. Создаем все сектора (сначала реальные призы, потом "Крути ещё раз")
	var sectors []domain.Sector
	for i := 0; i < sectorsCount; i++ {
		s := domain.Sector{}
		if i < len(prizes) {
			s.PrizeName = prizes[i]
			s.IsFreeSpin = false
		} else {
			s.PrizeName = "🔄 Крути ещё раз"
			s.IsFreeSpin = true
		}
		sectors = append(sectors, s)
	}

	// 🚀 НОВОЕ: Перемешиваем сектора на бэкенде
	sectors = shuffleSectors(sectors)

	// 5. Назначаем position после перемешивания
	for i := range sectors {
		sectors[i].Position = i + 1
	}

	// 6. Генерация токена
	token, err := generateToken()
	if err != nil {
		return nil, err
	}

	// 7. Создание
	l := &domain.Lottery{
		Name:          name,
		CreatorID:     creatorID,
		SectorsCount:  sectorsCount,
		TotalSpins:    totalSpins,
		SpinsLeft:     totalSpins,
		Status:        domain.StatusPending,
		DeepLinkToken: token,
		MaxWinsPerDay: maxWinsPerDay,
	}
	if err := s.repo.Create(ctx, creatorID, l, sectors); err != nil {
		return nil, err
	}

	return l, nil
}

// 🚀 НОВОЕ: Перемешивание секторов (Fisher-Yates shuffle)
func shuffleSectors(sectors []domain.Sector) []domain.Sector {
	shuffled := make([]domain.Sector, len(sectors))
	copy(shuffled, sectors)

	for i := len(shuffled) - 1; i > 0; i-- {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		j := int(n.Int64())
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	}

	return shuffled
}

func splitPrizes(input string) []string {
	// Разделяем по запятой или новой строке
	input = strings.ReplaceAll(input, "\n", ",")
	parts := strings.Split(input, ",")
	var result []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}

func (s *Service) Accept(ctx context.Context, token string, receiverID int64) (*domain.Lottery, error) {
	l, err := s.repo.GetByToken(ctx, token)
	if err != nil {
		return nil, err
	}
	if l.Status != domain.StatusPending {
		return nil, fmt.Errorf("лотерея уже была принята или завершена")
	}
	if err := s.repo.Accept(ctx, l.ID, receiverID); err != nil {
		return nil, err
	}
	l.ReceiverID = &receiverID
	l.Status = domain.StatusActive
	return l, nil
}
