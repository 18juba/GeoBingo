# syntax=docker/dockerfile:1

# Stage 1: Generate football catalogs deterministically offline from committed Football.TXT sources.
FROM python:3.12-alpine AS data-builder

WORKDIR /data

COPY brasileirao_data /data/brasileirao_data
COPY conmebol_data /data/conmebol_data

RUN cd /data/brasileirao_data \
    && python -m src.main --output /data/brasileirao.json \
    && cd /data/conmebol_data \
    && python -m src.main --output /data/conmebol.json

# Stage 2: Build Go binaries (also used as target for docker-compose.test.yml).
FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ ./
COPY --from=data-builder /data/brasileirao.json /data/conmebol.json ./

RUN CGO_ENABLED=0 GOOS=linux go build -tags timetzdata -ldflags="-s -w" -o geobingo-api . \
    && CGO_ENABLED=0 GOOS=linux go build -tags timetzdata -ldflags="-s -w" -o geobingo-migrate ./cmd/migrate \
    && CGO_ENABLED=0 GOOS=linux go build -tags timetzdata -ldflags="-s -w" -o geobingo-worker ./cmd/worker \
    && CGO_ENABLED=0 GOOS=linux go build -tags timetzdata -ldflags="-s -w" -o geobingo-admin ./cmd/admin

# Stage 3: Minimal non-root runtime image.
FROM alpine:3.20 AS runtime

RUN apk add --no-cache tzdata ca-certificates \
    && addgroup -S geobingo \
    && adduser -S -G geobingo geobingo

WORKDIR /app

COPY --from=builder --chown=geobingo:geobingo /app/geobingo-api /app/geobingo-migrate /app/geobingo-worker /app/geobingo-admin ./
COPY --from=builder --chown=geobingo:geobingo /app/countries.json /app/brasileirao.json /app/conmebol.json ./
COPY --from=builder --chown=geobingo:geobingo /app/db ./db

USER geobingo

EXPOSE 8080 9090 9091

CMD ["./geobingo-api", "-serve"]
