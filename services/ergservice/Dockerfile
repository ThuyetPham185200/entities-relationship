FROM golang:1.25

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY ./cmd ./cmd
COPY ./internal ./internal
COPY ./utils ./utils      

RUN go build -o ergservice ./cmd/main.go

EXPOSE 50051

CMD ["./ergservice"]
