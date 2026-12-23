package statsService

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"underground/internal/models"
	"unicode/utf8"
)

var InvalidPlayer = errors.New("invalid player name")

type StatsStorage interface {
	Save(ctx context.Context, event models.GameFinish) error
	Get(ctx context.Context, player string) (*models.PlayerStats, error)
}

type StatsCache interface {
	Get(ctx context.Context, player string) (*models.PlayerStats, bool, error)
	Set(ctx context.Context, stats *models.PlayerStats) error
	Delete(ctx context.Context, player string) error
}

type StatsService struct {
	storage StatsStorage
	cache   StatsCache
}

func NewStatsService(storage StatsStorage, cache StatsCache) *StatsService {
	return &StatsService{storage: storage, cache: cache}
}

func (s *StatsService) Handle(ctx context.Context, event models.GameFinish) error {
	if err := s.storage.Save(ctx, event); err != nil {
		return err
	}
	return s.cache.Delete(ctx, event.Player)
}

func (s *StatsService) GetPlayerStats(ctx context.Context, player string) (*models.PlayerStats, error) {
	player = strings.TrimSpace(player)
	if player == "" || utf8.RuneCountInString(player) > 50 {
		return nil, InvalidPlayer
	}
	stats, ok, err := s.cache.Get(ctx, player)
	if err == nil && ok {
		return stats, nil
	}
	if err != nil {
		slog.Warn("cache get", "error", err)
	}
	stats, err = s.storage.Get(ctx, player)
	if err != nil {
		return nil, err
	}
	if err := s.cache.Set(ctx, stats); err != nil {
		slog.Warn("cache set", "error", err)
	}
	return stats, nil
}
