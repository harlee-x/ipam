# Multi-stage Dockerfile for IPAM

# Stage 1: Build
FROM od-registry.tyszxc.com/golang:1.25-alpine AS builder


# Set working directory
WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN export GOPROXY=https://mirrors.aliyun.com/goproxy/,direct && go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o ipam main.go

# Stage 2: Runtime
FROM od-registry.tyszxc.com/alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata curl 

# Set timezone to Asia/Shanghai
ENV TZ=Asia/Shanghai

# Set working directory
WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/ipam /app/ipam

# Copy static files
COPY --from=builder /build/static /app/static

# Copy config file (optional, can be overridden with volume)
COPY config.yaml /app/config.yaml

# Expose port
EXPOSE 8089

# Health check
HEALTHCHECK --interval=60s --timeout=3s --start-period=5s --retries=3 \
  CMD curl -fsS http://localhost:8089/health || exit 1

# Run the application
CMD ["./ipam"]
