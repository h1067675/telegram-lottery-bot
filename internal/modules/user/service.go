package user

import (
	"context"
	"lottery-bot/internal/domain"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) EnsureUser(ctx context.Context, telegramID int64, username, firstName string) (*domain.User, error) {
	u := &domain.User{
		TelegramID: telegramID,
		Username:   username,
		FirstName:  firstName,
	}
	if err := s.repo.Upsert(ctx, u); err != nil {
		return nil, err
	}
	return s.repo.GetByTelegramID(ctx, telegramID)
}
