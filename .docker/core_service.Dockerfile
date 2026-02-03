FROM --platform=linux/amd64 golang:1.24 AS builder

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY core_service ./core_service
COPY pkg ./pkg
COPY proto ./proto

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -extldflags '-static'" \
    -o /app/core \
    ./core_service/cmd/main.go

FROM --platform=linux/amd64 debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates tzdata && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /app/core /app/core
COPY core_service/config/config.yaml /app/config.yml

RUN mkdir -p /app/core_service/config && \
    cp /app/config.yml /app/core_service/config/config.yaml

RUN chmod +x /app/core

EXPOSE 50051

ENTRYPOINT ["/app/core"]
CMD ["-config=/app/config.yml"]
