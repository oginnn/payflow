# Stage 1: Build binary
FROM golang:1.26.8-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o notification-service ./cmd/main.go

# Stage 2: Final lightweight image
FROM alpine:3.20
WORKDIR /app
COPY --from=builder /app/notification-service .

CMD ["./notification-service"]