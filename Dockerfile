FROM golang:1.27-alpine AS builder

WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG APP_VERSION=1.0.0
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w -X main.version=${APP_VERSION}" -o /out/hotel ./cmd/hotel
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/seed-admin ./cmd/seed-admin

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata && adduser -D -H -u 10001 appuser
WORKDIR /app

COPY --from=builder /out/hotel /app/hotel
COPY --from=builder /out/migrate /app/migrate
COPY --from=builder /out/seed-admin /app/seed-admin
COPY --from=builder /app/db/migrations /app/db/migrations

USER appuser
EXPOSE 8080

ENTRYPOINT ["/app/hotel"]
