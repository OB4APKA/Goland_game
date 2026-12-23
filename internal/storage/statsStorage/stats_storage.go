package statsStorage

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"underground/internal/models"
)

type StatsStorage struct{ db *pgxpool.Pool }

func NewStatsStorage(ctx context.Context, db *pgxpool.Pool) (*StatsStorage, error) {
	_, err := db.Exec(ctx, `CREATE TABLE IF NOT EXISTS game_results (
 game_id TEXT PRIMARY KEY,
 player TEXT NOT NULL,
 won BOOLEAN NOT NULL,
 ore INT NOT NULL,
 moves INT NOT NULL
 )`)
	if err != nil {
		return nil, err
	}
	_, err = db.Exec(ctx, `CREATE INDEX IF NOT EXISTS game_results_player_idx ON game_results(player)`)
	if err != nil {
		return nil, err
	}
	return &StatsStorage{db: db}, nil
}

func (s *StatsStorage) Save(ctx context.Context, event models.GameFinish) error {
	_, err := s.db.Exec(ctx, `INSERT INTO game_results (game_id,player,won,ore,moves)
 VALUES ($1,$2,$3,$4,$5) ON CONFLICT (game_id) DO NOTHING`, event.GameID, event.Player, event.Won, event.Ore, event.Moves)
	return err
}

func (s *StatsStorage) Get(ctx context.Context, player string) (*models.PlayerStats, error) {
	stats := &models.PlayerStats{Player: player}
	err := s.db.QueryRow(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE won),
 COUNT(*) FILTER (WHERE NOT won), COALESCE(SUM(ore),0)
 FROM game_results WHERE player=$1`, player).Scan(&stats.Games, &stats.Won, &stats.Lost, &stats.Ore)
	if err != nil {
		return nil, err
	}
	return stats, nil
}
