.PHONY: tools generate-api deps up down test cov

tools:
	go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.35.1
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.22.0
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@v2.22.0

generate-api:
	PATH="$$(go env GOPATH)/bin:$$PATH" ./scripts/generate.sh

deps: generate-api
	go mod tidy

up:
	docker compose up --build -d

down:
	docker compose down

test:
	go test ./...

cov:
	go test -coverprofile=coverage.out ./internal/services/...
	go tool cover -func=coverage.out

.PHONY: cov-all
cov-all:
	go test -coverprofile=coverage-all.out ./...
	go tool cover -func=coverage-all.out
