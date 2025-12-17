FROM golang:alpine AS builder

WORKDIR /app

RUN apk add --no-cache git gcc musl-dev

RUN go env -w GOEXPERIMENT=jsonv2

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o tg-bot-monitor ./cmd/main.go

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

COPY --from=builder /app/tg-bot-monitor .

RUN mkdir -p /app/config

CMD ["./tg-bot-monitor"]