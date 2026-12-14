package fulfillment

import (
	"context"
	"errors"
	"lottery-bot/internal/domain"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrRequestNotFound = errors.New("fulfillment request not found")
	ErrAlreadyExists   = errors.New("fulfillment request already exists for this spin")
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, spinResultID int64, lotteryID uuid.UUID, autoConfirmAt time.Time) (*domain.FulfillmentRequest, error) {
	var req domain.FulfillmentRequest
	err := r.db.QueryRow(ctx, `
		INSERT INTO fulfillment_requests (spin_result_id, lottery_id, status, auto_confirm_at)
		VALUES ($1, $2, 'pending', $3)
		RETURNING id, status, requested_at, auto_confirm_at`,
		spinResultID, lotteryID, autoConfirmAt,
	).Scan(&req.ID, &req.Status, &req.RequestedAt, &req.AutoConfirmAt)

	if err != nil {
		return nil, err
	}
	req.SpinResultID = spinResultID
	req.LotteryID = lotteryID
	return &req, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*domain.FulfillmentRequest, error) {
	var req domain.FulfillmentRequest
	err := r.db.QueryRow(ctx, `
		SELECT id, spin_result_id, lottery_id, status, requested_at, responded_at, auto_confirm_at
		FROM fulfillment_requests WHERE id = $1`, id).
		Scan(&req.ID, &req.SpinResultID, &req.LotteryID, &req.Status, &req.RequestedAt, &req.RespondedAt, &req.AutoConfirmAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRequestNotFound
		}
		return nil, err
	}
	return &req, nil
}

func (r *Repository) UpdateStatus(ctx context.Context, id int64, status domain.FulfillmentStatus) error {
	var respondedAt *time.Time
	if status != domain.FulfillmentPending {
		now := time.Now()
		respondedAt = &now
	}
	_, err := r.db.Exec(ctx, `
		UPDATE fulfillment_requests 
		SET status = $1, responded_at = $2 
		WHERE id = $3 AND status = 'pending'`,
		status, respondedAt, id)
	return err
}

// FindExpiredPending находит все запросы, которые должны быть автоподтверждены
func (r *Repository) FindExpiredPending(ctx context.Context) ([]domain.FulfillmentRequest, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, spin_result_id, lottery_id, status, requested_at, responded_at, auto_confirm_at
		FROM fulfillment_requests
		WHERE status = 'pending' AND auto_confirm_at <= NOW()`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reqs []domain.FulfillmentRequest
	for rows.Next() {
		var req domain.FulfillmentRequest
		if err := rows.Scan(&req.ID, &req.SpinResultID, &req.LotteryID, &req.Status, &req.RequestedAt, &req.RespondedAt, &req.AutoConfirmAt); err != nil {
			return nil, err
		}
		reqs = append(reqs, req)
	}
	return reqs, nil
}

// HasPendingOrConfirmedRequest проверяет, есть ли уже активный запрос на этот спин
func (r *Repository) HasPendingOrConfirmedRequest(ctx context.Context, spinResultID int64) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM fulfillment_requests 
			WHERE spin_result_id = $1 AND status IN ('pending', 'confirmed', 'auto_confirmed')
		)`, spinResultID).Scan(&exists)
	return exists, err
}

// GetReceiverTelegramID получает telegram_id получателя лотереи
func (r *Repository) GetReceiverTelegramID(ctx context.Context, lotteryID uuid.UUID) (int64, error) {
	var tgID int64
	err := r.db.QueryRow(ctx, `
		SELECT u.telegram_id 
		FROM lotteries l
		JOIN users u ON u.id = l.receiver_id
		WHERE l.id = $1`, lotteryID).Scan(&tgID)
	return tgID, err
}

// GetCreatorTelegramID получает telegram_id создателя лотереи
func (r *Repository) GetCreatorTelegramID(ctx context.Context, lotteryID uuid.UUID) (int64, error) {
	var tgID int64
	err := r.db.QueryRow(ctx, `
		SELECT u.telegram_id 
		FROM lotteries l
		JOIN users u ON u.id = l.creator_id
		WHERE l.id = $1`, lotteryID).Scan(&tgID)
	return tgID, err
}

// GetPrizeNameBySpinID получает название подарка по ID спина
func (r *Repository) GetPrizeNameBySpinID(ctx context.Context, spinResultID int64) (string, error) {
	var name string
	err := r.db.QueryRow(ctx, `SELECT prize_name FROM spin_results WHERE id = $1`, spinResultID).Scan(&name)
	return name, err
}

// CountActiveFulfillments считает количество активных (pending) fulfillment-запросов для лотереи
func (r *Repository) CountActiveFulfillments(ctx context.Context, lotteryID uuid.UUID) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM fulfillment_requests
		WHERE lottery_id = $1 AND status = 'pending'`, lotteryID).Scan(&count)
	return count, err
}
