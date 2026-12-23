FROM golang:1.23-bookworm AS build
WORKDIR /src
ENV GOPROXY=https://goproxy.cn|https://goproxy.io|direct
ENV GOTOOLCHAIN=local
RUN apt-get update && apt-get install -y --no-install-recommends protobuf-compiler libprotobuf-dev ca-certificates && rm -rf /var/lib/apt/lists/*
COPY go.mod ./
RUN go mod download
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.35.1 && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1 && \
    go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.22.0 && \
    go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@v2.22.0
COPY . .
RUN ./scripts/generate.sh
ARG SERVICE=game
RUN CGO_ENABLED=0 go build -mod=mod -o /out/app ./cmd/${SERVICE}

FROM alpine:3.20
WORKDIR /app
COPY --from=build /out/app /app/app
COPY --from=build /src/internal/pb/swagger /app/internal/pb/swagger
COPY --from=build /src/internal/ui/static /app/internal/ui/static
COPY config.docker.yaml /app/config.docker.yaml
ENV configPath=/app/config.docker.yaml
CMD ["/app/app"]
