package gameFinishedConsumer

import (
	"context"
	"encoding/json"
	"github.com/segmentio/kafka-go"
	"log/slog"
	"time"
	"underground/internal/models"
)

type Handler interface {
	Handle(context.Context, models.GameFinish) error
}

type Consumer struct {
	reader  *kafka.Reader
	handler Handler
}

func NewConsumer(addr, topic string, handler Handler) *Consumer {
	return &Consumer{reader: kafka.NewReader(kafka.ReaderConfig{Brokers: []string{addr}, Topic: topic, GroupID: "stats-service", MinBytes: 1, MaxBytes: 1e6, MaxWait: time.Second}), handler: handler}
}

func wait(ctx context.Context) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(time.Second):
		return true
	}
}

func (c *Consumer) Consume(ctx context.Context) {
	defer c.reader.Close()
	for ctx.Err() == nil {
		msg, err := c.reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Error("kafka read", "error", err)
			if !wait(ctx) {
				return
			}
			continue
		}
		var event models.GameFinish
		if err := json.Unmarshal(msg.Value, &event); err != nil || event.GameID == "" || event.Player == "" {
			slog.Error("invalid game event", "error", err)
		} else {
			for {
				err = c.handler.Handle(ctx, event)
				if err == nil {
					break
				}
				slog.Error("save game result", "error", err)
				if !wait(ctx) {
					return
				}
			}
		}
		for {
			err = c.reader.CommitMessages(ctx, msg)
			if err == nil {
				break
			}
			slog.Error("kafka commit", "error", err)
			if !wait(ctx) {
				return
			}
		}
	}
}
