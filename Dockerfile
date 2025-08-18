# Multi-stage Dockerfile for GopherEvals
# Optimized for production deployment with minimal attack surface

# Build stage
FROM golang:1.24-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Set working directory
WORKDIR /app

# Copy go mod files first for better layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build arguments for version information
ARG VERSION=dev
ARG BUILD_TIME
ARG GIT_COMMIT

# Build the binary with optimizations
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-X main.version=${VERSION} -X main.buildTime=${BUILD_TIME} -X main.gitCommit=${GIT_COMMIT} -s -w" \
    -a -installsuffix cgo \
    -o gopherevals \
    cmd/gopherevals/main.go

# Verify the binary works
RUN ./gopherevals --version

# Production stage
FROM scratch AS production

# Import from builder
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo/
COPY --from=builder /app/gopherevals /usr/local/bin/gopherevals

# Create non-root user
USER 65534:65534

# Set entrypoint
ENTRYPOINT ["/usr/local/bin/gopherevals"]

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/usr/local/bin/gopherevals", "--version"]

# Metadata
LABEL org.opencontainers.image.title="GopherEvals" \
      org.opencontainers.image.description="Advanced LLM/Agent Evaluation Framework" \
      org.opencontainers.image.vendor="GopherEvals Project" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.source="https://github.com/swartisan/gopherevals" \
      org.opencontainers.image.documentation="https://github.com/swartisan/gopherevals/wiki"

# Alternative distroless image for those who prefer a bit more tooling
FROM gcr.io/distroless/static-debian12:nonroot AS distroless

# Copy timezone data
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo/

# Copy the binary
COPY --from=builder /app/gopherevals /usr/local/bin/gopherevals

# Use nonroot user
USER nonroot:nonroot

# Set entrypoint
ENTRYPOINT ["/usr/local/bin/gopherevals"]

# Debug stage (includes shell and debugging tools)
FROM alpine:latest AS debug

# Install debugging and utility tools
RUN apk add --no-cache \
    ca-certificates \
    curl \
    jq \
    bash \
    htop \
    strace \
    tcpdump \
    net-tools

# Copy the binary
COPY --from=builder /app/gopherevals /usr/local/bin/gopherevals

# Create non-root user
RUN adduser -D -s /bin/bash gopherevals
USER gopherevals

# Set working directory
WORKDIR /home/gopherevals

# Set entrypoint
ENTRYPOINT ["/usr/local/bin/gopherevals"]

# Development stage (includes Go toolchain for live development)
FROM golang:1.24-alpine AS development

# Install development dependencies
RUN apk add --no-cache \
    git \
    make \
    bash \
    curl \
    jq \
    vim \
    ca-certificates

# Install development tools
RUN go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest && \
    go install github.com/air-verse/air@latest && \
    go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest

# Set working directory
WORKDIR /app

# Copy source code
COPY . .

# Install dependencies
RUN go mod download

# Set up development environment
ENV GO111MODULE=on
ENV CGO_ENABLED=0

# Default command for development
CMD ["air", "-c", ".air.toml"]

# Testing stage (for running tests in CI)
FROM golang:1.24-alpine AS testing

# Install test dependencies
RUN apk add --no-cache git ca-certificates make

# Set working directory
WORKDIR /app

# Copy source code
COPY . .

# Install dependencies
RUN go mod download

# Run tests by default
CMD ["go", "test", "-v", "./..."]