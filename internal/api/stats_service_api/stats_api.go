package stats_service_api

import (
	"context"
	"errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"log/slog"
	pb "underground/internal/pb/models"
	"underground/internal/pb/stats_api"
	"underground/internal/services/statsService"
)

type StatsServiceAPI struct {
	stats_api.UnimplementedStatsServiceServer
	service *statsService.StatsService
}

func NewStatsServiceAPI(service *statsService.StatsService) *StatsServiceAPI {
	return &StatsServiceAPI{service: service}
}

func (s *StatsServiceAPI) GetPlayerStats(ctx context.Context, req *stats_api.GetPlayerStatsRequest) (*pb.PlayerStatsModel, error) {
	stats, err := s.service.GetPlayerStats(ctx, req.GetPlayer())
	if errors.Is(err, statsService.InvalidPlayer) {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err != nil {
		slog.Error("stats service", "error", err)
		return nil, status.Error(codes.Unavailable, "stats service unavailable")
	}
	return &pb.PlayerStatsModel{Player: stats.Player, Games: stats.Games, Won: stats.Won, Lost: stats.Lost, Ore: stats.Ore}, nil
}
