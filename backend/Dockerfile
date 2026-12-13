FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -tags timetzdata -ldflags="-s -w" -o geobingo-api .
RUN CGO_ENABLED=0 GOOS=linux go build -tags timetzdata -ldflags="-s -w" -o geobingo-migrate ./cmd/migrate
RUN CGO_ENABLED=0 GOOS=linux go build -tags timetzdata -ldflags="-s -w" -o geobingo-worker ./cmd/worker

RUN CGO_ENABLED=0 GOOS=linux go build -tags timetzdata -ldflags="-s -w" -o geobingo-admin ./cmd/admin

FROM alpine:3.20

RUN apk add --no-cache tzdata

WORKDIR /app

COPY --from=builder /app/geobingo-api .
COPY --from=builder /app/geobingo-migrate .
COPY --from=builder /app/geobingo-worker .
COPY --from=builder /app/geobingo-admin .

COPY --from=builder /app/countries.json .
COPY --from=builder /app/brasileirao.json .
COPY --from=builder /app/conmebol.json .

COPY --from=builder /app/db ./db

EXPOSE 8080 9090 9091

CMD ["./geobingo-api", "-serve"]
