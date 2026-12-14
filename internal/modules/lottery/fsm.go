package lottery

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type CreateState string

const (
	StateCreateNone        CreateState = "none"
	StateCreateAwaitName   CreateState = "await_name"
	StateCreateAwaitCount  CreateState = "await_count"
	StateCreateAwaitPrizes CreateState = "await_prizes"
	StateCreateAwaitSpins  CreateState = "await_spins"
	StateCreateAwaitMaxWins CreateState = "await_max_wins"
)

type CreateData struct {
	State           CreateState `json:"state"`
	Name            string
	SectorsCount    int         `json:"sectors_count"`
	PrizesInput     string      `json:"prizes_input"`
	TotalSpins      int         `json:"total_spins"`
	MaxWinsPerDay   int         `json:"max_wins_per_day"`
}

type FSM struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewFSM(rdb *redis.Client) *FSM {
	return &FSM{rdb: rdb, ttl: 15 * time.Minute}
}

func (f *FSM) Set(ctx context.Context, telegramID int64, data *CreateData) error {
	bytes, _ := json.Marshal(data)
	key := fmt.Sprintf("fsm:create:%d", telegramID)
	return f.rdb.Set(ctx, key, bytes, f.ttl).Err()
}

func (f *FSM) Get(ctx context.Context, telegramID int64) (*CreateData, error) {
	key := fmt.Sprintf("fsm:create:%d", telegramID)
	val, err := f.rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		return &CreateData{State: StateCreateNone}, nil
	}
	if err != nil {
		return nil, err
	}
	var data CreateData
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		return nil, err
	}
	return &data, nil
}

func (f *FSM) Clear(ctx context.Context, telegramID int64) error {
	key := fmt.Sprintf("fsm:create:%d", telegramID)
	return f.rdb.Del(ctx, key).Err()
}
