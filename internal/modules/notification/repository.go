package notification

import (
	"context"
	"database/sql"
	"lottery-bot/internal/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

// LotterySummary содержит данные для финального отчета
type LotterySummary struct {
	CreatorTelegramID int64
	DeepLinkToken     string
	TotalSpins        int
	SpinsLeft         int
	FinalNotifSent    bool
	Status            domain.LotteryStatus
}

func (r *Repository) GetLotterySummary(ctx context.Context, lotteryID uuid.UUID) (*LotterySummary, error) {
	var s LotterySummary
	err := r.db.QueryRow(ctx, `
		SELECT u.telegram_id, l.deep_link_token, l.total_spins, l.spins_left, l.final_notif_sent, l.status
		FROM lotteries l
		JOIN users u ON u.id = l.creator_id
		WHERE l.id = $1`, lotteryID).
		Scan(&s.CreatorTelegramID, &s.DeepLinkToken, &s.TotalSpins, &s.SpinsLeft, &s.FinalNotifSent, &s.Status)
	return &s, err
}

// WonPrizeDetail содержит информацию о выигранном подарке и его статусе
type WonPrizeDetail struct {
	PrizeName         string
	SpinNumber        int
	FulfillmentStatus *domain.FulfillmentStatus
}

func (r *Repository) GetWonPrizesDetails(ctx context.Context, lotteryID uuid.UUID) ([]WonPrizeDetail, error) {
	rows, err := r.db.Query(ctx, `
		SELECT s.prize_name, s.spin_number, f.status
		FROM spin_results s
		LEFT JOIN fulfillment_requests f ON f.spin_result_id = s.id
		WHERE s.lottery_id = $1 AND s.is_free_spin = FALSE
		ORDER BY s.spin_number ASC`, lotteryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prizes []WonPrizeDetail
	for rows.Next() {
		var p WonPrizeDetail
		var status sql.NullString
		if err := rows.Scan(&p.PrizeName, &p.SpinNumber, &status); err != nil {
			return nil, err
		}
		if status.Valid {
			s := domain.FulfillmentStatus(status.String)
			p.FulfillmentStatus = &s
		}
		prizes = append(prizes, p)
	}
	return prizes, nil
}

func (r *Repository) MarkFinalNotificationSent(ctx context.Context, lotteryID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `UPDATE lotteries SET final_notif_sent = TRUE WHERE id = $1`, lotteryID)
	return err
}

func (r *Repository) MarkLotteryCompleted(ctx context.Context, lotteryID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `
		UPDATE lotteries 
		SET status = 'completed', completed_at = NOW() 
		WHERE id = $1 AND status != 'completed'`, lotteryID)
	return err
}

// HasPendingFulfillments проверяет, есть ли незавершенные запросы на исполнение
func (r *Repository) HasPendingFulfillments(ctx context.Context, lotteryID uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM fulfillment_requests f
			JOIN spin_results s ON s.id = f.spin_result_id
			WHERE f.lottery_id = $1 AND s.is_free_spin = FALSE AND f.status IN ('pending', 'declined')
		)`, lotteryID).Scan(&exists)
	return exists, err
}
