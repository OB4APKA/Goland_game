package bootstrap

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"underground/config"
	"underground/internal/api/stats_service_api"
	"underground/internal/consumer/gameFinishedConsumer"
	"underground/internal/pb/stats_api"
	"underground/internal/services/statsService"
	"underground/internal/storage/statsCache"
	"underground/internal/storage/statsStorage"
)

func AppRunStats(cfg *config.Config, swaggerPath string) error {
	ctx, cancel := Context()
	defer cancel()
	db, err := pgxpool.New(ctx, cfg.Database.DSN)
	if err != nil {
		return err
	}
	defer db.Close()
	storage, err := statsStorage.NewStatsStorage(ctx, db)
	if err != nil {
		return err
	}
	redisClient := redis.NewClient(&redis.Options{Addr: cfg.Redis.Addr})
	defer redisClient.Close()
	service := statsService.NewStatsService(storage, statsCache.NewStatsCache(redisClient))
	consumer := gameFinishedConsumer.NewConsumer(cfg.Kafka.Addr, cfg.Kafka.Topic, service)
	runCtx, stop := context.WithCancel(context.Background())
	defer stop()
	go consumer.Consume(runCtx)
	api := stats_service_api.NewStatsServiceAPI(service)
	server := grpc.NewServer()
	stats_api.RegisterStatsServiceServer(server, api)
	go RunGRPC(":50052", server)
	mux := Gateway()
	if err := stats_api.RegisterStatsServiceHandlerFromEndpoint(runCtx, mux, "localhost:50052", DialOptions()); err != nil {
		return err
	}
	return RunHTTP(":8082", swaggerPath, mux, false)
}
