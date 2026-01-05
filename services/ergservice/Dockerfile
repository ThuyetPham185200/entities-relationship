# =====================
# 1️⃣ BUILD STAGE
# =====================
FROM golang:1.25-bookworm AS builder

WORKDIR /app

RUN apt-get update && apt-get install -y \
    gcc \
    g++ \
    make \
    librdkafka-dev \
    ca-certificates \
 && rm -rf /var/lib/apt/lists/*

COPY go.mod go.sum ./
RUN go mod download

COPY ./cmd ./cmd
COPY ./internal ./internal
COPY ./utils ./utils

RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 \
    go build -o ergservice ./cmd/main.go


# =====================
# 2️⃣ RUNTIME STAGE
# =====================
FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y \
    librdkafka1 \
    ca-certificates \
 && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=builder /app/ergservice .

CMD ["./ergservice"]
