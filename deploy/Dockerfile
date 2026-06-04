# ============================
# Stage 1: Build stage
# ============================
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY ../go.mod ./go.sum ./

RUN go mod download

COPY ../.. ./

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app ./cmd/main.go

# ============================
# Stage 2: Final image
# ============================
FROM alpine:3.21.3
RUN addgroup -S appgroup && adduser -S appuser -G appgroup

WORKDIR /app

USER appuser

COPY --from=builder /app/app ./app

COPY --from=builder /app/migrations ./migrations

ENV CONFIG_PATH=/app/.env

EXPOSE 8080
ENTRYPOINT ["./app"]