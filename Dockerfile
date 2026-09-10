# syntax=docker/dockerfile:1

FROM golang:1.26.5-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

RUN mkdir -p /out

# goose не зависит от вашего кода — ставим ДО COPY . .
RUN CGO_ENABLED=0 go install github.com/pressly/goose/v3/cmd/goose@v3.27.3 \
    && cp "$(go env GOPATH)/bin/goose" /out/goose

COPY . .

RUN CGO_ENABLED=0 go build -trimpath -o /out/exelpa ./cmd/exelpa

FROM alpine:3.20
RUN apk add --no-cache ca-certificates \
    && addgroup -S exelpa && adduser -S exelpa -G exelpa

WORKDIR /app
COPY --from=builder /out/exelpa /usr/local/bin/exelpa
COPY --from=builder /out/goose /usr/local/bin/goose
COPY internal/migration ./internal/migration

USER exelpa
ENTRYPOINT ["exelpa"]
