# ==========================
# Build stage
# ==========================
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Download dependencies first so Docker can cache them
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code and build one small binary
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o server ./cmd/server

# ==========================
# Run stage
# ==========================
FROM alpine:3.20

WORKDIR /app

# Run as a normal user, not root
RUN adduser -D -u 10001 app

COPY --from=builder /app/server .
COPY --from=builder /app/migrations ./migrations

USER app

EXPOSE 5000

HEALTHCHECK --interval=30s --timeout=5s --retries=3 \
  CMD wget -qO- http://localhost:5000/health || exit 1

CMD ["./server"]
