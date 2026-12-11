package user

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type State string

const (
	StateNone               State = "none"
	StateAwaitLotteryAccept State = "await_lottery_accept"
)

type FSMData struct {
	State   State  `json:"state"`
	Payload string `json:"payload,omitempty"` // здесь будем хранить токен лотереи
}

type FSM struct {
	rdb *redis.Client
	ttl time.Duration
}

func NewFSM(rdb *redis.Client) *FSM {
	return &FSM{rdb: rdb, ttl: 10 * time.Minute}
}

func (f *FSM) SetState(ctx context.Context, telegramID int64, state State, payload string) error {
	data := FSMData{State: state, Payload: payload}
	bytes, _ := json.Marshal(data)
	key := fmt.Sprintf("fsm:user:%d", telegramID)
	return f.rdb.Set(ctx, key, bytes, f.ttl).Err()
}

func (f *FSM) GetState(ctx context.Context, telegramID int64) (*FSMData, error) {
	key := fmt.Sprintf("fsm:user:%d", telegramID)
	val, err := f.rdb.Get(ctx, key).Result()
	if err == redis.Nil {
		return &FSMData{State: StateNone}, nil
	}
	if err != nil {
		return nil, err
	}
	var data FSMData
	if err := json.Unmarshal([]byte(val), &data); err != nil {
		return nil, err
	}
	return &data, nil
}

func (f *FSM) Clear(ctx context.Context, telegramID int64) error {
	key := fmt.Sprintf("fsm:user:%d", telegramID)
	return f.rdb.Del(ctx, key).Err()
}
