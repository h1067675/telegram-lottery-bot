package spin

import (
	"context"
	"database/sql"
	"errors"
	"lottery-bot/internal/domain"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrSpinNotFound    = errors.New("spin result not found")
	ErrNoSpinsLeft     = errors.New("no spins left")
	ErrLotteryInactive = errors.New("lottery is not active")
	ErrNotReceiver     = errors.New("you are not the receiver of this lottery")
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

type WonPrizeDTO struct {
	SpinResultID      int64
	PrizeName         string
	IsFreeSpin        bool
	SpinNumber        int
	WonAt             time.Time
	FulfillmentID     *int64
	FulfillmentStatus *domain.FulfillmentStatus
}

func (r *Repository) GetLotteryForSpin(ctx context.Context, lotteryID uuid.UUID, receiverTelegramID int64) (*domain.Lottery, error) {
	var l domain.Lottery
	err := r.db.QueryRow(ctx, `SELECT l.id, l.creator_id, l.receiver_id, l.sectors_count, l.total_spins, l.spins_left, l.status FROM lotteries l JOIN users u ON u.id = l.receiver_id WHERE l.id = $1 AND u.telegram_id = $2`, lotteryID, receiverTelegramID).
		Scan(&l.ID, &l.CreatorID, &l.ReceiverID, &l.SectorsCount, &l.TotalSpins, &l.SpinsLeft, &l.Status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLotteryInactive
		}
		return nil, err
	}
	if l.Status != domain.StatusActive {
		return nil, ErrLotteryInactive
	}
	if l.SpinsLeft <= 0 {
		return nil, ErrNoSpinsLeft
	}
	return &l, nil
}

func (r *Repository) GetSectors(ctx context.Context, lotteryID uuid.UUID) ([]domain.Sector, error) {
	rows, err := r.db.Query(ctx, `SELECT id, lottery_id, position, prize_name, is_free_spin, won_at FROM lottery_sectors WHERE lottery_id = $1 ORDER BY position ASC`, lotteryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sectors []domain.Sector
	for rows.Next() {
		var s domain.Sector
		if err := rows.Scan(&s.ID, &s.LotteryID, &s.Position, &s.PrizeName, &s.IsFreeSpin, &s.WonAt); err != nil {
			return nil, err
		}
		sectors = append(sectors, s)
	}
	return sectors, nil
}

func (r *Repository) GetNextSpinNumber(ctx context.Context, lotteryID uuid.UUID) (int, error) {
	var n int
	err := r.db.QueryRow(ctx, `SELECT COALESCE(MAX(spin_number), 0) + 1 FROM spin_results WHERE lottery_id = $1`, lotteryID).Scan(&n)
	return n, err
}

func (r *Repository) SaveSpin(ctx context.Context, spin *domain.SpinResult, decrementSpins bool) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx, `
		INSERT INTO spin_results (lottery_id, spin_number, sector_id, prize_name, is_free_spin, target_angle)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at`,
		spin.LotteryID, spin.SpinNumber, spin.SectorID, spin.PrizeName, spin.IsFreeSpin, spin.TargetAngle,
	).Scan(&spin.ID, &spin.CreatedAt)
	if err != nil {
		return err
	}

	if decrementSpins {
		_, err = tx.Exec(ctx, `UPDATE lotteries SET spins_left = spins_left - 1 WHERE id = $1`, spin.LotteryID)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *Repository) GetSpinByID(ctx context.Context, spinID int64) (*domain.SpinResult, error) {
	var s domain.SpinResult
	var wonAt sql.NullTime
	err := r.db.QueryRow(ctx, `
		SELECT sr.id, sr.lottery_id, sr.spin_number, sr.sector_id, sr.prize_name, sr.is_free_spin, sr.target_angle, sr.confirmed, sr.created_at, ls.won_at
		FROM spin_results sr
		JOIN lottery_sectors ls ON ls.id = sr.sector_id
		WHERE sr.id = $1`, spinID).
		Scan(&s.ID, &s.LotteryID, &s.SpinNumber, &s.SectorID, &s.PrizeName, &s.IsFreeSpin, &s.TargetAngle, &s.Confirmed, &s.CreatedAt, &wonAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSpinNotFound
		}
		return nil, err
	}
	if wonAt.Valid {
		s.WonAt = &wonAt.Time
	}
	return &s, nil
}

func (r *Repository) ConfirmSpin(ctx context.Context, spinID int64) error {
	_, err := r.db.Exec(ctx, `UPDATE spin_results SET confirmed = TRUE WHERE id = $1`, spinID)
	return err
}

func (r *Repository) GetSpinsLeft(ctx context.Context, lotteryID uuid.UUID) (int, error) {
	var n int
	err := r.db.QueryRow(ctx, `SELECT spins_left FROM lotteries WHERE id = $1`, lotteryID).Scan(&n)
	return n, err
}

func (r *Repository) GetWonPrizes(ctx context.Context, lotteryID uuid.UUID) ([]WonPrizeDTO, error) {
	rows, err := r.db.Query(ctx, `SELECT s.id, s.prize_name, s.is_free_spin, s.spin_number, s.created_at, f.id, f.status FROM spin_results s LEFT JOIN fulfillment_requests f ON f.spin_result_id = s.id WHERE s.lottery_id = $1 AND s.is_free_spin = FALSE ORDER BY s.spin_number ASC`, lotteryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prizes []WonPrizeDTO
	for rows.Next() {
		var p WonPrizeDTO
		var fStatus sql.NullString
		var fID sql.NullInt64
		if err := rows.Scan(&p.SpinResultID, &p.PrizeName, &p.IsFreeSpin, &p.SpinNumber, &p.WonAt, &fID, &fStatus); err != nil {
			return nil, err
		}
		if fID.Valid {
			p.FulfillmentID = &fID.Int64
			status := domain.FulfillmentStatus(fStatus.String)
			p.FulfillmentStatus = &status
		}
		prizes = append(prizes, p)
	}
	return prizes, nil
}

func (r *Repository) GetLotteryIDBySpinID(ctx context.Context, spinID int64) (uuid.UUID, error) {
	var lotteryID uuid.UUID
	err := r.db.QueryRow(ctx, `SELECT lottery_id FROM spin_results WHERE id = $1`, spinID).Scan(&lotteryID)
	if err != nil {
		return uuid.Nil, err
	}
	return lotteryID, nil
}

// MarkSectorAsFreeSpin помечает сектор как уже выигранный, сохраняя оригинальное название
func (r *Repository) MarkSectorAsFreeSpin(ctx context.Context, sectorID int64) error {
	_, err := r.db.Exec(ctx, `UPDATE lottery_sectors SET is_free_spin = TRUE WHERE id = $1`, sectorID)
	return err
}

// MarkSectorAsWon помечает сектор как выигранный
func (r *Repository) MarkSectorAsWon(ctx context.Context, sectorID int64) error {
	_, err := r.db.Exec(ctx, `UPDATE lottery_sectors SET won_at = NOW() WHERE id = $1`, sectorID)
	return err
}

// MarkFulfillmentPending помечает спин как ожидающий исполнения получателем
func (r *Repository) MarkFulfillmentPending(ctx context.Context, spinID int64, lotteryID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO fulfillment_requests (spin_result_id, lottery_id, status, auto_confirm_at)
		VALUES ($1, $2, 'pending', CURRENT_TIMESTAMP + INTERVAL '7 days')
		ON CONFLICT (spin_result_id) DO UPDATE SET status = 'pending'`,
		spinID, lotteryID)
	return err
}

// CountActiveFulfillments считает количество активных (pending) fulfillment-запросов для лотереи
func (r *Repository) CountActiveFulfillments(ctx context.Context, lotteryID uuid.UUID) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM fulfillment_requests
		WHERE lottery_id = $1 AND status = 'pending'`, lotteryID).Scan(&count)
	return count, err
}
