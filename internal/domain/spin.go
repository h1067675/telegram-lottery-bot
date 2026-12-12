package domain

import (
	"time"

	"github.com/google/uuid"
)

type SpinResult struct {
	ID          int64
	LotteryID   uuid.UUID
	SpinNumber  int
	SectorID    int64
	PrizeName   string
	IsFreeSpin  bool
	TargetAngle float64
	Confirmed   bool
	CreatedAt   time.Time
	WonAt       *time.Time
}
