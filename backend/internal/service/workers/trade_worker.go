package workers

import (
	db "analyzer-backend/internal/adapter/db"
	"analyzer-backend/internal/adapter/db/repos"
	"analyzer-backend/internal/service/events"
	mathtools "analyzer-backend/internal/service/math_tools"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type TradeDBWorker struct {
	RedisClient  *redis.Client
	ConsumerName string
}

func (w *TradeDBWorker) Start(ctx context.Context) {
	err := w.RedisClient.XGroupCreateMkStream(ctx, events.TradeStreamName, events.TradeGroupName, "0").Err()
	if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		log.Fatalf("failed to create redis consumer group: %v", err)
	}

	log.Printf("--- TradeDBWorker (%s) started ---", w.ConsumerName)

	for {
		select {
		case <-ctx.Done():
			log.Println("--- TradeDBWorker stopping ---")
			return
		default:
			w.processBatch(ctx)
		}
	}
}

func (w *TradeDBWorker) processBatch(ctx context.Context) {
	streams, err := w.RedisClient.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    events.TradeGroupName,
		Consumer: w.ConsumerName,
		Streams:  []string{events.TradeStreamName, ">"},
		Count:    50,              // handle till 50 trades during single DB connection
		Block:    2 * time.Second, // wait for new actions for 2 sec
	}).Result()

	if err != nil {
		if err != redis.Nil && ctx.Err() == nil {
			log.Printf("redis XReadGroup error: %v", err)
		}
		return
	}

	dbConn, err := db.GetDBConnection()
	if err != nil {
		log.Printf("worker failed to get DB connection: %v", err)
		time.Sleep(time.Second)
		return
	}
	defer dbConn.Close(ctx)

	tradeRepo := repos.Trade{DBConn: dbConn}
	strategyRepo := repos.Strategy{DBConn: dbConn}

	for _, stream := range streams {
		for _, msg := range stream.Messages {
			rawPayload, ok := msg.Values["payload"].(string)
			if !ok {
				log.Printf("invalid message format in stream, id: %s", msg.ID)
				w.RedisClient.XAck(ctx, events.TradeStreamName, events.TradeGroupName, msg.ID)
				continue
			}

			var event events.TradeEvent
			if err := json.Unmarshal([]byte(rawPayload), &event); err != nil {
				log.Printf("failed to unmarshal trade event (id %s): %v", msg.ID, err)
				w.RedisClient.XAck(ctx, events.TradeStreamName, events.TradeGroupName, msg.ID)
				continue
			}

			if err := w.handleEvent(ctx, &tradeRepo, &strategyRepo, event); err != nil {
				// if the message fails don't remove it. Stay message in wait queue
				log.Printf("failed to save trade event to DB (id %s): %v", msg.ID, err)
				continue
			}

			w.RedisClient.XAck(ctx, events.TradeStreamName, events.TradeGroupName, msg.ID)
		}
	}
}

func (w *TradeDBWorker) handleEvent(ctx context.Context, tradeRepo *repos.Trade, strategyRepo *repos.Strategy, event events.TradeEvent) error {
	switch event.EventType {
	case events.EventTradeOpened:
		_, err := tradeRepo.Create(repos.TradeInstance{
			Id:         &event.TradeID,
			StrategyId: event.StrategyID,
			IsActive:   true,
			OpenedAt:   event.Timestamp,
		})
		return err

	case events.EventTradeClosed:
		pnl := 0.0
		if event.PnlAbs != nil {
			pnl = *event.PnlAbs
		}
		if err := tradeRepo.CloseTrade(ctx, event.TradeID, event.StrategyID, pnl, event.Timestamp); err != nil {
			return err
		}
		w.evaluateEWMARisk(ctx, tradeRepo, event.StrategyID, event.TradeID, pnl)
		return nil

	case events.EventStrategyOnline:
		return strategyRepo.UpdateHeartbeat(ctx, event.StrategyID, "online", event.Timestamp, 0)

	case events.EventStrategyHeartbeat:
		uptime := int64(0)
		if event.UptimeSeconds != nil {
			uptime = *event.UptimeSeconds
		}
		return strategyRepo.UpdateHeartbeat(ctx, event.StrategyID, "online", event.Timestamp, uptime)

	case events.EventStrategyOffline:
		uptime := int64(0)
		if event.UptimeSeconds != nil {
			uptime = *event.UptimeSeconds
		}
		return strategyRepo.UpdateHeartbeat(ctx, event.StrategyID, "offline", event.Timestamp, uptime)

	case events.EventRiskAlertAck:
		reRepo := repos.RiskEvent{DBConn: tradeRepo.DBConn}
		return reRepo.Acknowledge(ctx, event.TradeID)

	default:
		return fmt.Errorf("unknown event type: %s", event.EventType)
	}
}

func (w *TradeDBWorker) evaluateEWMARisk(
	ctx context.Context,
	tradeRepo *repos.Trade,
	strategyID uuid.UUID,
	closedTradeID uuid.UUID,
	lastPnl float64,
) {
	// Only evaluate shutdown threshold on losing trades
	if lastPnl >= 0 {
		return
	}

	rrRepo := repos.RiskRule{DBConn: tradeRepo.DBConn}
	rules, err := rrRepo.ReadByStrategyId(strategyID)
	if err != nil || len(rules) == 0 {
		return
	}

	allTrades, err := tradeRepo.ReadByStrategyId(strategyID)
	if err != nil {
		log.Printf("evaluateEWMARisk: failed to read trades: %v", err)
		return
	}

	// ReadByStrategyId returns trades ordered by opened_at DESC;
	// reverse into chronological order and exclude the just-closed trade
	var priorPnls []float64
	for i := len(allTrades) - 1; i >= 0; i-- {
		tr := allTrades[i]
		if tr.IsActive || tr.ClosedAt == nil || tr.PnlAbs == nil {
			continue
		}
		if tr.Id != nil && *tr.Id == closedTradeID {
			continue
		}
		priorPnls = append(priorPnls, *tr.PnlAbs)
	}

	// Require at least 5 prior closed trades for stable EWMA variance estimate
	if len(priorPnls) < 5 {
		return
	}

	_, var99Abs := mathtools.CalculateEWMAVolatilityAndVaR99(0, priorPnls, mathtools.DefaultEWMAAlpha)
	ewmaStdDevAbs := var99Abs / mathtools.ZScore99
	if ewmaStdDevAbs <= 0 {
		return
	}

	lossAbs := math.Abs(lastPnl)
	reRepo := repos.RiskEvent{DBConn: tradeRepo.DBConn}

	for _, rule := range rules {
		if !rule.IsEnabled || rule.Id == nil {
			continue
		}

		limit := rule.ThresholdValue * ewmaStdDevAbs
		if lossAbs > limit {
			now := time.Now().UTC()
			eventID, err := reRepo.Create(repos.RiskEventInstance{
				RuleId:         *rule.Id,
				TriggeredValue: math.Round(lossAbs*100) / 100,
				Acknowledged:   false,
				CreatedAt:      now,
			})
			if err != nil {
				log.Printf("evaluateEWMARisk: failed to create risk_event: %v", err)
				continue
			}

			alert := events.RiskShutdownAlert{
				EventID:        eventID,
				RuleID:         *rule.Id,
				StrategyID:     strategyID,
				Action:         "SHUTDOWN",
				Reason:         "Trade loss exceeded predicted EWMA threshold",
				TriggeredValue: math.Round(lossAbs*100) / 100,
				ThresholdLimit: math.Round(limit*100) / 100,
				Timestamp:      now,
			}

			payload, err := json.Marshal(alert)
			if err == nil {
				channel := events.RiskAlertsChannelPrefix + strategyID.String()
				if err := w.RedisClient.Publish(ctx, channel, payload).Err(); err != nil {
					log.Printf("evaluateEWMARisk: failed to publish alert to redis: %v", err)
				} else {
					log.Printf("RISK ALERT published for strategy %s (loss=%.2f > limit=%.2f)", strategyID, lossAbs, limit)
				}
			}
		}
	}
}
