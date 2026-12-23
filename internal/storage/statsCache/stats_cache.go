package statsCache

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/redis/go-redis/v9"
	"time"
	"underground/internal/models"
)

type StatsCache struct{ client *redis.Client }

func NewStatsCache(client *redis.Client) *StatsCache { return &StatsCache{client: client} }

func (c *StatsCache) Get(ctx context.Context, player string) (*models.PlayerStats, bool, error) {
	data, err := c.client.Get(ctx, "stats:"+player).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	var stats models.PlayerStats
	if err := json.Unmarshal(data, &stats); err != nil {
		return nil, false, err
	}
	return &stats, true, nil
}

func (c *StatsCache) Set(ctx context.Context, stats *models.PlayerStats) error {
	data, err := json.Marshal(stats)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, "stats:"+stats.Player, data, time.Minute).Err()
}

func (c *StatsCache) Delete(ctx context.Context, player string) error {
	return c.client.Del(ctx, "stats:"+player).Err()
}
