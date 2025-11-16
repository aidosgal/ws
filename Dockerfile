FROM golang:1.25-alpine AS builder

RUN apk update && apk add --no-cache curl ca-certificates git tzdata bash

WORKDIR /opt/app

RUN go env -w GOCACHE=/go-cache
RUN go env -w GOMODCACHE=/gomod-cache

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/gomod-cache go mod download

COPY . .

RUN go build -o /go/bin/websocket ./cmd/

FROM alpine:3.19

RUN addgroup -S alem && adduser -S -g alem alem
USER alem

WORKDIR /app
COPY --from=builder --chown=transline:transline /go/bin/websocket .

ENTRYPOINT ["/app/websocket"]

