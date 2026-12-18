# Stage 1: Build binary
FROM golang:1.25-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/server

# Stage 2: Minimal runtime image
FROM alpine:3.20
WORKDIR /app

RUN apk --no-cache add ca-certificates
COPY --from=builder /app/server .

EXPOSE 5000
CMD ["./server"]