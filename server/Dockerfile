FROM golang:1.26-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/rentsync-api ./cmd/api \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/rentsync-seed ./cmd/seed

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata \
 && adduser -D -H -u 10001 rentsync

WORKDIR /srv
COPY --from=builder /out/rentsync-api /usr/local/bin/rentsync-api
COPY --from=builder /out/rentsync-seed /usr/local/bin/rentsync-seed

USER rentsync
EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/rentsync-api"]
