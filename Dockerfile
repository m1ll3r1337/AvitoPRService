FROM golang:1.25.1-alpine

RUN apk add --no-cache bash curl

RUN go install github.com/pressly/goose/v3/cmd/goose@latest
WORKDIR /app

COPY . .
RUN go build cmd/main.go

ENTRYPOINT ["sh", "-c", \
    "DB_SOURCE=\"postgresql://$DB_USER:$DB_PASSWORD@db:$DB_PORT/$DB_NAME?sslmode=$DB_SSLMODE\" && \
    goose -dir ./migration postgres \"$DB_SOURCE\" up && \
    exec ./main"]