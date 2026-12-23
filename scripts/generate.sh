#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
mkdir -p internal/pb/swagger
protoc -I api -I /usr/include --go_out=internal/pb --go_opt=paths=source_relative \
 --go-grpc_out=internal/pb --go-grpc_opt=paths=source_relative \
 api/models/game_model.proto api/models/stats_model.proto api/game_api/game.proto api/stats_api/stats.proto
protoc -I api -I /usr/include --grpc-gateway_out=internal/pb --grpc-gateway_opt=paths=source_relative \
 --openapiv2_out=internal/pb/swagger api/game_api/game.proto api/stats_api/stats.proto
