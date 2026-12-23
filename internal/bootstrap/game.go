package bootstrap

import (
	"context"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"underground/config"
	"underground/internal/api/game_service_api"
	"underground/internal/pb/game_api"
	"underground/internal/pb/stats_api"
	"underground/internal/producer/gameProducer"
	"underground/internal/services/gameService"
	"underground/internal/storage/gameStorage"
)

func AppRun(cfg *config.Config, swaggerPath string) error {
	redisClient := redis.NewClient(&redis.Options{Addr: cfg.Redis.Addr})
	defer redisClient.Close()
	ctx, cancel := Context()
	err := redisClient.Ping(ctx).Err()
	cancel()
	if err != nil {
		return err
	}
	storage := gameStorage.NewGameStorage(redisClient)
	producer := gameProducer.NewGameProducer(cfg.Kafka.Addr, cfg.Kafka.Topic)
	defer producer.Close()
	service := gameService.NewGameService(storage, producer)
	conn, err := grpc.NewClient(cfg.StatsAddr, DialOptions()...)
	if err != nil {
		return err
	}
	defer conn.Close()
	api := game_service_api.NewGameServiceAPI(service, stats_api.NewStatsServiceClient(conn))
	server := grpc.NewServer()
	game_api.RegisterGameServiceServer(server, api)
	go RunGRPC(":50051", server)
	mux := Gateway()
	if err := game_api.RegisterGameServiceHandlerFromEndpoint(context.Background(), mux, "localhost:50051", DialOptions()); err != nil {
		return err
	}
	return RunHTTP(":8080", swaggerPath, mux, true)
}
