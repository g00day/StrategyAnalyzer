package redis

import (
	"analyzer-backend/internal/service/events"
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type TradeProducer struct {
	Client *redis.Client
}

func (p *TradeProducer) PublishTradeEvent(ctx context.Context, event events.TradeEvent) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal trade event: %w", err)
	}

	err = p.Client.XAdd(ctx, &redis.XAddArgs{
		Stream: events.TradeStreamName,
		MaxLen: 100000, // limit stream length in memory
		Approx: true,
		Values: map[string]interface{}{
			"payload": payload,
		},
	}).Err()

	if err != nil {
		return fmt.Errorf("failed to push trade event to redis stream: %w", err)
	}

	return nil
}
