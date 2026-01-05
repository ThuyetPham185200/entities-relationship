# =====================
# 1️⃣ BUILD STAGE
# =====================
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Needed if dùng private repo / git
RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY ./cmd ./cmd
COPY ./internal ./internal
COPY ./model ./model
COPY ./utils ./utils

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o gatewayapi ./cmd/main.go


# =====================
# 2️⃣ RUNTIME STAGE
# =====================
FROM alpine:3.18

WORKDIR /app

# Copy binary only
COPY --from=builder /app/gatewayapi .

EXPOSE 8080

CMD ["./gatewayapi"]
