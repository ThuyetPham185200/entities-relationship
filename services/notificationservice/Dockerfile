# ---------- BUILD STAGE ----------
FROM golang:1.25-bookworm AS builder

WORKDIR /app

# Kafka cần CGO + gcc + glibc
RUN apt-get update && apt-get install -y \
    gcc \
    libc6-dev \
    pkg-config \
    && rm -rf /var/lib/apt/lists/*

COPY go.mod go.sum ./
RUN go mod download

COPY ./cmd ./cmd
COPY ./internal ./internal
COPY ./utils ./utils

RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 \
    go build -o notisservice ./cmd/main.go


# ---------- RUNTIME STAGE ----------
FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=builder /app/notisservice .

CMD ["./notisservice"]
