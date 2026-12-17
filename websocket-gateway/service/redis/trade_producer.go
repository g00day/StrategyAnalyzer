package redis

import (
	"context"
	"encoding/json"
	"fmt"

	"websocket-gateway/service/events"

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

	return p.Client.XAdd(ctx, &redis.XAddArgs{
		Stream: events.TradeStreamName,
		MaxLen: 100000,
		Approx: true,
		Values: map[string]interface{}{
			"payload": payload,
		},
	}).Err()
}
