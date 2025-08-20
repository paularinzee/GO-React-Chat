FROM golang:1.24-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download


COPY . .

# Build the Go binary
RUN go build -o server ./main.go

# Stage 2: Minimal runtime image
FROM alpine:latest

WORKDIR /app

# Copy the binary from builder
COPY --from=builder /app/server .

# Expose the backend port
EXPOSE 8080

# Run the server
CMD ["./server"]
