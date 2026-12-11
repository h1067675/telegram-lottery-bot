package domain

import (
	"time"

	"github.com/google/uuid"
)

type FulfillmentStatus string

const (
	FulfillmentPending       FulfillmentStatus = "pending"
	FulfillmentConfirmed     FulfillmentStatus = "confirmed"
	FulfillmentDeclined      FulfillmentStatus = "declined"
	FulfillmentAutoConfirmed FulfillmentStatus = "auto_confirmed"
)

type FulfillmentRequest struct {
	ID            int64
	SpinResultID  int64
	LotteryID     uuid.UUID
	Status        FulfillmentStatus
	RequestedAt   time.Time
	RespondedAt   *time.Time
	AutoConfirmAt time.Time
}
