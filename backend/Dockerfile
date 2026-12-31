# syntax=docker/dockerfile:1

# -----------------------------------------------------------------------------
# Development — hot reload with Air
# -----------------------------------------------------------------------------
FROM golang:1.23-alpine AS development

# gcc + musl-dev are required for `go test -race`; the official Alpine Go image defaults CGO off.
RUN apk add --no-cache git ca-certificates tzdata curl gcc musl-dev

ENV CGO_ENABLED=1

WORKDIR /app

RUN go install github.com/air-verse/air@v1.61.7

COPY go.mod go.sum* ./
RUN if [ -f go.sum ]; then go mod download; fi

COPY . .

EXPOSE 8080

CMD ["air", "-c", ".air.toml"]

# -----------------------------------------------------------------------------
# Builder — compile static binary
# -----------------------------------------------------------------------------
FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /src

COPY go.mod go.sum* ./
RUN if [ -f go.sum ]; then go mod download; else go mod download || true; fi

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/sneakvault-api ./cmd/api

# -----------------------------------------------------------------------------
# Production — minimal runtime image
# -----------------------------------------------------------------------------
FROM alpine:3.20 AS production

RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -H -u 10001 appuser

WORKDIR /app

COPY --from=builder /out/sneakvault-api /app/sneakvault-api
# The API applies these files on startup from the relative default path "migrations".
COPY --from=builder --chown=appuser:appuser /src/migrations /app/migrations

USER appuser

EXPOSE 8080

ENTRYPOINT ["/app/sneakvault-api"]
