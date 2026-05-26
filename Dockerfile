
FROM golang:1.25-alpine AS builder
WORKDIR /app

RUN apk add --no-cache git

RUN go install github.com/pressly/goose/v3/cmd/goose@latest

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o api-server ./cmd/api/main.go

FROM alpine:latest
WORKDIR /app

COPY --from=builder /app/api-server .
COPY --from=builder /app/database/migrations ./migrations

COPY --from=builder /go/bin/goose /usr/local/bin/goose

CMD ["sh", "-c", "goose -dir ./migrations postgres \"host=db user=postgres password=postgres dbname=org_db sslmode=disable\" up && ./api-server"]
