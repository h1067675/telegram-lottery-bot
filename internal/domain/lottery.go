package domain

import (
	"time"

	"github.com/google/uuid"
)

type LotteryStatus string

const (
	StatusPending   LotteryStatus = "pending"
	StatusActive    LotteryStatus = "active"
	StatusCompleted LotteryStatus = "completed"
)

type Lottery struct {
	ID              uuid.UUID
	Name            string
	CreatorID       int64
	ReceiverID      *int64 // nil пока не принята
	SectorsCount    int
	TotalSpins      int
	SpinsLeft       int
	Status          LotteryStatus
	DeepLinkToken   string
	MaxWinsPerDay   int // 0 = без ограничений (для старых лотерей)
	CreatedAt       time.Time
	CompletedAt     *time.Time
	FinalNotifSent  bool
}

type Sector struct {
	ID         int64
	LotteryID  uuid.UUID
	Position   int
	PrizeName  string
	IsFreeSpin bool
	WonAt      *time.Time
}
