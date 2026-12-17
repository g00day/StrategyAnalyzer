package risks

import (
	"context"
	"encoding/json"
	"log"

	s "websocket-gateway/service"

	"github.com/redis/go-redis/v9"
)

const RiskAlertsChannelPrefix = "risks:alerts:"

// RedisClient is initialized in main.go
var RedisClient *redis.Client

func StreamRisks(client *s.Client, done <-chan struct{}) {
	if RedisClient == nil {
		log.Println("risks stream error: redis client is not initialized")
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	channel := RiskAlertsChannelPrefix + client.StrategyID.String()
	pubsub := RedisClient.Subscribe(ctx, channel)
	defer pubsub.Close()

	ch := pubsub.Channel()

	for {
		select {
		case <-done:
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}

			err := client.SendJSON(s.OutgoingWebsocketMessage{
				Type:    "RISK_ALERT",
				Payload: json.RawMessage(msg.Payload),
			})
			if err != nil {
				log.Printf("failed to send RISK_ALERT to strategy %s: %v", client.StrategyID, err)
				return
			}
		}
	}
}
