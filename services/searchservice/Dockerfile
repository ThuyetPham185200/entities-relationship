# 1️⃣ Base image (force amd64)
FROM --platform=linux/amd64 golang:1.25

# 2️⃣ Set working directory
WORKDIR /app

# 3️⃣ Copy Go modules and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# 4️⃣ Copy source code
COPY ./cmd ./cmd
COPY ./internal ./internal

# 5️⃣ Build the app for linux/amd64
RUN GOOS=linux GOARCH=amd64 go build -o searchservice ./cmd/main.go

# 6️⃣ Expose service port for Docker
EXPOSE 9010

# 7️⃣ Start the app
CMD ["./searchservice"]
