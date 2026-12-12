package lottery

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"lottery-bot/internal/domain"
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

func (s *Service) Create(ctx context.Context, creatorID int64, name string, sectorsCount int, prizesInput string, totalSpins int) (*domain.Lottery, error) {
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

	// 3. НОВАЯ ВАЛИДАЦИЯ: количество попыток не должно превышать количество реальных подарков
	if totalSpins > len(prizes) {
		return nil, fmt.Errorf("количество попыток (%d) не может превышать количество реальных подарков (%d)", totalSpins, len(prizes))
	}

	// 4. Заполнение остатка "Крути ещё раз"
	var sectors []domain.Sector
	for i := 0; i < sectorsCount; i++ {
		s := domain.Sector{Position: i + 1}
		if i < len(prizes) {
			s.PrizeName = prizes[i]
			s.IsFreeSpin = false
		} else {
			s.PrizeName = "🔄 Крути ещё раз"
			s.IsFreeSpin = true
		}
		sectors = append(sectors, s)
	}

	// 5. Генерация токена
	token, err := generateToken()
	if err != nil {
		return nil, err
	}

	// 6. Создание
	l := &domain.Lottery{
		Name:          name, // <-- ДОБАВЛЕНО
		CreatorID:     creatorID,
		SectorsCount:  sectorsCount,
		TotalSpins:    totalSpins,
		SpinsLeft:     totalSpins,
		Status:        domain.StatusPending,
		DeepLinkToken: token,
	}
	if err := s.repo.Create(ctx, creatorID, l, sectors); err != nil {
		return nil, err
	}

	return l, nil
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
