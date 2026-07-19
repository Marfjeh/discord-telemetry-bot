FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /out/discord-telemetry-bot ./cmd/bot

FROM alpine:3.22

RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=builder /out/discord-telemetry-bot .

VOLUME ["/data"]
ENV DB_PATH=/data/emoji_usage.db

ENTRYPOINT ["/app/discord-telemetry-bot"]
