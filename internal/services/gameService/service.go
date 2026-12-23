package gameService

import (
	"context"
	"underground/internal/models"
)

type GameStorage interface {
	Get(ctx context.Context, id string) (*Game, error)
	Save(ctx context.Context, game *Game) error
}

type GameProducer interface {
	Publish(ctx context.Context, event models.GameFinish) error
}

type GameService struct {
	storage  GameStorage
	producer GameProducer
}

func NewGameService(storage GameStorage, producer GameProducer) *GameService {
	return &GameService{storage: storage, producer: producer}
}

func (s *GameService) CreateGame(ctx context.Context, player string) (*GameView, error) {
	game, err := NewGame(player)
	if err != nil {
		return nil, err
	}
	if err := s.storage.Save(ctx, game); err != nil {
		return nil, err
	}
	return game.View(), nil
}

func (s *GameService) GetGame(ctx context.Context, id string) (*GameView, error) {
	game, err := s.storage.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return game.View(), nil
}

func (s *GameService) Dig(ctx context.Context, id string, x, y int) (*GameView, error) {
	game, err := s.storage.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if game.Status != StatusPlaying {
		if game.Published {
			return nil, GameOver
		}
		if err := s.publish(ctx, game); err != nil {
			return nil, err
		}
		return game.View(), nil
	}
	if err := game.Dig(x, y); err != nil {
		return nil, err
	}
	if err := s.storage.Save(ctx, game); err != nil {
		return nil, err
	}
	if game.Status != StatusPlaying {
		if err := s.publish(ctx, game); err != nil {
			return nil, err
		}
	}
	return game.View(), nil
}

func (s *GameService) publish(ctx context.Context, game *Game) error {
	event := models.GameFinish{GameID: game.ID, Player: game.Player, Won: game.Status == StatusWon, Ore: game.Ore, Moves: game.Moves}
	if err := s.producer.Publish(ctx, event); err != nil {
		return err
	}
	game.Published = true
	return s.storage.Save(ctx, game)
}
