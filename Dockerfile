FROM golang:alpine AS builder
WORKDIR /src

RUN apk add --no-cache bash git

COPY go.work go.work.sum ./
COPY . .

RUN mkdir -p /src/auth-service/migrations /src/project-service/migrations

RUN go env -w GOEXPERIMENT=jsonv2
RUN go work sync

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /app/bin/auth-service ./auth-service/cmd/auth-service

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /app/bin/migrate-auth ./auth-service/cmd/migrate

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /app/bin/project-service ./project-service/cmd/app

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /app/bin/migrate-project ./project-service/cmd/migrate

FROM alpine:latest AS runtime
WORKDIR /app

COPY --from=builder /app /app

COPY --from=builder /src/auth-service/migrations /app/auth-service/migrations
COPY --from=builder /src/project-service/migrations /app/project-service/migrations

FROM runtime AS authservice
EXPOSE 8080
ENTRYPOINT ["/app/bin/auth-service"]

FROM runtime AS migrate-auth
ENTRYPOINT ["/app/bin/migrate-auth"]

FROM runtime AS projectservice
EXPOSE 8081
EXPOSE 50051
ENTRYPOINT ["/app/bin/project-service"]

FROM runtime AS migrate-project
ENTRYPOINT ["/app/bin/migrate-project"]
