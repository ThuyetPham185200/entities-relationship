# Use the official Golang 1.25 image as the base image (contains Go compiler + tools)
FROM golang:1.25

# Set the working directory inside the container to /app
# All following commands will run inside this folder
WORKDIR /app

# Copy go.mod and go.sum first (for dependency caching)
COPY go.mod go.sum ./

# Download all Go module dependencies
RUN go mod download

# Copy source code folders into container
# ./cmd -> /app/cmd
COPY ./cmd ./cmd
# ./internal -> /app/internal
COPY ./internal ./internal
# ./utils -> /app/utils
COPY ./utils ./utils

# Build the Go application
#   -o ergservice → compile binary name
#   ./cmd/main.go → entrypoint source file
RUN go build -o ergservice ./cmd/main.go

# Expose port 50051 to outside the container (gRPC)
EXPOSE 50051

# The command executed when the container starts
# Runs the compiled binary
CMD ["./ergservice"]
