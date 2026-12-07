## build
FROM golang:1.27.1-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /auth-api ./cmd \
    && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /auth-seed ./cmd/seed

## deploy
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

COPY --from=build /auth-api /auth-api
COPY --from=build /auth-seed /auth-seed

EXPOSE 5003

ENTRYPOINT [ "/auth-api" ]
