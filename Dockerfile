# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install build dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -o syncit .

# Final stage
FROM alpine:3.19

WORKDIR /app

# Install runtime dependencies
RUN apk add --no-cache \
    rsync \
    ca-certificates \
    tzdata \
    && rm -rf /var/cache/apk/*

# Copy built binary
COPY --from=builder /app/syncit .

# Create data directory
RUN mkdir -p /data

# Expose port
EXPOSE 8080

# Run the application
CMD ["./syncit"]