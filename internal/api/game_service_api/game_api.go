package game_service_api

import (
	"context"
	"errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"log/slog"
	"underground/internal/pb/game_api"
	pb "underground/internal/pb/models"
	"underground/internal/pb/stats_api"
	"underground/internal/services/gameService"
)

type GameServiceAPI struct {
	game_api.UnimplementedGameServiceServer
	service *gameService.GameService
	stats   stats_api.StatsServiceClient
}

func NewGameServiceAPI(service *gameService.GameService, stats stats_api.StatsServiceClient) *GameServiceAPI {
	return &GameServiceAPI{service: service, stats: stats}
}

func toModel(view *gameService.GameView) *pb.GameModel {
	return &pb.GameModel{Id: view.ID, Player: view.Player, Cells: view.Cells, Moves: int32(view.Moves), Ore: int32(view.Ore), Status: view.Status}
}

func apiError(err error) error {
	switch {
	case errors.Is(err, gameService.InvalidPlayer), errors.Is(err, gameService.InvalidCell):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, gameService.GameNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, gameService.CellOpened), errors.Is(err, gameService.GameOver):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		slog.Error("game service", "error", err)
		return status.Error(codes.Unavailable, "game service unavailable")
	}
}

func (s *GameServiceAPI) CreateGame(ctx context.Context, req *game_api.CreateGameRequest) (*pb.GameModel, error) {
	view, err := s.service.CreateGame(ctx, req.GetPlayer())
	if err != nil {
		return nil, apiError(err)
	}
	return toModel(view), nil
}

func (s *GameServiceAPI) GetGame(ctx context.Context, req *game_api.GetGameRequest) (*pb.GameModel, error) {
	view, err := s.service.GetGame(ctx, req.GetGameId())
	if err != nil {
		return nil, apiError(err)
	}
	return toModel(view), nil
}

func (s *GameServiceAPI) Dig(ctx context.Context, req *game_api.DigRequest) (*pb.GameModel, error) {
	view, err := s.service.Dig(ctx, req.GetGameId(), int(req.GetX()), int(req.GetY()))
	if err != nil {
		return nil, apiError(err)
	}
	return toModel(view), nil
}

func (s *GameServiceAPI) GetPlayerStats(ctx context.Context, req *game_api.GetPlayerStatsRequest) (*pb.PlayerStatsModel, error) {
	return s.stats.GetPlayerStats(ctx, &stats_api.GetPlayerStatsRequest{Player: req.GetPlayer()})
}
