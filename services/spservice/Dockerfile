# ---------- BUILD STAGE ----------
FROM golang:1.25-bookworm AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY ./cmd ./cmd
COPY ./internal ./internal
COPY ./utils ./utils

RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 \
    go build -o spservice ./cmd/main.go


# ---------- RUNTIME STAGE ----------
FROM debian:bookworm-slim

WORKDIR /app

# copy ONLY the binary
COPY --from=builder /app/spservice .

CMD ["./spservice"]
