package workers

import (
	db "analyzer-backend/internal/adapter/db"
	"analyzer-backend/internal/adapter/db/repos"
	"analyzer-backend/internal/service/events"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"time"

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
				// Не вызываем XAck при ошибке БД — сообщение останется в очереди на повтор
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
		return tradeRepo.CloseTrade(ctx, event.TradeID, event.StrategyID, pnl, event.Timestamp)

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

	default:
		return fmt.Errorf("unknown event type: %s", event.EventType)
	}
}
