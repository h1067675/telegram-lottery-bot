package lottery

import (
	"context"
	"errors"
	"lottery-bot/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrLotteryNotFound = errors.New("lottery not found")
	ErrDailyLimit      = errors.New("daily limit of 3 lotteries exceeded")
	ErrTokenExists     = errors.New("token already exists")
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// CountActiveToday теперь принимает telegram_id
func (r *Repository) CountActiveToday(ctx context.Context, telegramID int64) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM lotteries l
		JOIN users u ON u.id = l.creator_id
		WHERE u.telegram_id = $1 
		AND l.created_at > NOW() - INTERVAL '24 hours' 
		AND l.status != 'completed'`, telegramID).Scan(&count)
	return count, err
}

// Create теперь принимает telegram_id создателя
func (r *Repository) Create(ctx context.Context, creatorTelegramID int64, l *domain.Lottery, sectors []domain.Sector) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx, `
		INSERT INTO lotteries (creator_id, name, sectors_count, total_spins, spins_left, status, deep_link_token, max_wins_per_day)
		VALUES ((SELECT id FROM users WHERE telegram_id = $1), $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`,
		creatorTelegramID, l.Name, l.SectorsCount, l.TotalSpins, l.SpinsLeft, l.Status, l.DeepLinkToken, l.MaxWinsPerDay,
	).Scan(&l.ID)
	if err != nil {
		return err
	}

	for _, s := range sectors {
		s.LotteryID = l.ID
		_, err = tx.Exec(ctx, `
			INSERT INTO lottery_sectors (lottery_id, position, prize_name, is_free_spin)
			VALUES ($1, $2, $3, $4)`,
			s.LotteryID, s.Position, s.PrizeName, s.IsFreeSpin)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *Repository) GetByToken(ctx context.Context, token string) (*domain.Lottery, error) {
	var l domain.Lottery
	err := r.db.QueryRow(ctx, `SELECT id, name, creator_id, receiver_id, sectors_count, total_spins, spins_left, status, deep_link_token, created_at, completed_at, final_notif_sent, max_wins_per_day FROM lotteries WHERE deep_link_token = $1`, token).
		Scan(&l.ID, &l.Name, &l.CreatorID, &l.ReceiverID, &l.SectorsCount, &l.TotalSpins, &l.SpinsLeft, &l.Status, &l.DeepLinkToken, &l.CreatedAt, &l.CompletedAt, &l.FinalNotifSent, &l.MaxWinsPerDay)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLotteryNotFound
		}
		return nil, err
	}
	return &l, nil
}

// Accept теперь принимает telegram_id получателя
func (r *Repository) Accept(ctx context.Context, lotteryID uuid.UUID, receiverTelegramID int64) error {
	_, err := r.db.Exec(ctx, `
		UPDATE lotteries 
		SET receiver_id = (SELECT id FROM users WHERE telegram_id = $1), status = 'active' 
		WHERE id = $2 AND status = 'pending'`, receiverTelegramID, lotteryID)
	return err
}

// GetCreatedByUser теперь принимает telegram_id
func (r *Repository) GetCreatedByUser(ctx context.Context, telegramID int64) ([]domain.Lottery, error) {
	rows, err := r.db.Query(ctx, `SELECT l.id, l.name, l.creator_id, l.receiver_id, l.sectors_count, l.total_spins, l.spins_left, l.status, l.deep_link_token, l.created_at, l.completed_at, l.final_notif_sent, l.max_wins_per_day FROM lotteries l JOIN users u ON u.id = l.creator_id WHERE u.telegram_id = $1 ORDER BY l.created_at DESC`, telegramID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lotteries []domain.Lottery
	for rows.Next() {
		var l domain.Lottery
		if err := rows.Scan(&l.ID, &l.Name, &l.CreatorID, &l.ReceiverID, &l.SectorsCount, &l.TotalSpins, &l.SpinsLeft, &l.Status, &l.DeepLinkToken, &l.CreatedAt, &l.CompletedAt, &l.FinalNotifSent, &l.MaxWinsPerDay); err != nil {
			return nil, err
		}
		lotteries = append(lotteries, l)
	}
	return lotteries, nil
}

// GetReceivedByUser теперь принимает telegram_id
func (r *Repository) GetReceivedByUser(ctx context.Context, telegramID int64) ([]domain.Lottery, error) {
	rows, err := r.db.Query(ctx, `SELECT l.id, l.name, l.creator_id, l.receiver_id, l.sectors_count, l.total_spins, l.spins_left, l.status, l.deep_link_token, l.created_at, l.completed_at, l.final_notif_sent, l.max_wins_per_day FROM lotteries l JOIN users u ON u.id = l.receiver_id WHERE u.telegram_id = $1 ORDER BY l.created_at DESC`, telegramID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lotteries []domain.Lottery
	for rows.Next() {
		var l domain.Lottery
		if err := rows.Scan(&l.ID, &l.Name, &l.CreatorID, &l.ReceiverID, &l.SectorsCount, &l.TotalSpins, &l.SpinsLeft, &l.Status, &l.DeepLinkToken, &l.CreatedAt, &l.CompletedAt, &l.FinalNotifSent, &l.MaxWinsPerDay); err != nil {
			return nil, err
		}
		lotteries = append(lotteries, l)
	}
	return lotteries, nil
}

func (r *Repository) GetSectors(ctx context.Context, lotteryID uuid.UUID) ([]domain.Sector, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, lottery_id, position, prize_name, is_free_spin
		FROM lottery_sectors WHERE lottery_id = $1 ORDER BY position ASC`, lotteryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sectors []domain.Sector
	for rows.Next() {
		var s domain.Sector
		if err := rows.Scan(&s.ID, &s.LotteryID, &s.Position, &s.PrizeName, &s.IsFreeSpin); err != nil {
			return nil, err
		}
		sectors = append(sectors, s)
	}
	return sectors, nil
}
