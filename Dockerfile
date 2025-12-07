FROM golang:alpine AS builder

WORKDIR /app

RUN go env -w GOEXPERIMENT=jsonv2

COPY . .

RUN go work sync

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o auth-service ./auth-service/cmd/auth-service
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o migrate ./auth-service/cmd/migrate

FROM alpine:latest AS runtime

WORKDIR /app

COPY --from=builder /app/auth-service .
COPY --from=builder /app/migrate .

FROM runtime AS api
EXPOSE 8080
ENTRYPOINT ["./auth-service"]

FROM runtime AS migrate
COPY --from=builder /app/auth-service/migrations ./migrations
ENTRYPOINT ["./migrate"]
