package gameProducer

import (
	"context"
	"encoding/json"
	"github.com/segmentio/kafka-go"
	"time"
	"underground/internal/models"
)

type GameProducer struct{ writer *kafka.Writer }

func NewGameProducer(addr, topic string) *GameProducer {
	return &GameProducer{writer: &kafka.Writer{Addr: kafka.TCP(addr), Topic: topic, RequiredAcks: kafka.RequireAll, AllowAutoTopicCreation: true, WriteTimeout: 5 * time.Second, MaxAttempts: 3, Balancer: &kafka.Hash{}}}
}

func (p *GameProducer) Publish(ctx context.Context, event models.GameFinish) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	return p.writer.WriteMessages(ctx, kafka.Message{Key: []byte(event.GameID), Value: data})
}

func (p *GameProducer) Close() error { return p.writer.Close() }
