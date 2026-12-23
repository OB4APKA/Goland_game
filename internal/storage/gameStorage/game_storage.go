package gameStorage

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/redis/go-redis/v9"
	"time"
	"underground/internal/services/gameService"
)

type GameStorage struct{ client *redis.Client }

func NewGameStorage(client *redis.Client) *GameStorage { return &GameStorage{client: client} }

func (s *GameStorage) Get(ctx context.Context, id string) (*gameService.Game, error) {
	data, err := s.client.Get(ctx, "game:"+id).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, gameService.GameNotFound
	}
	if err != nil {
		return nil, err
	}
	var game gameService.Game
	if err := json.Unmarshal(data, &game); err != nil {
		return nil, err
	}
	return &game, nil
}

func (s *GameStorage) Save(ctx context.Context, game *gameService.Game) error {
	data, err := json.Marshal(game)
	if err != nil {
		return err
	}
	return s.client.Set(ctx, "game:"+game.ID, data, time.Hour).Err()
}
