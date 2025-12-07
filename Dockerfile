# 1. Build stage
FROM golang:1.23 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o gateway ./cmd/app

# 2. Run stage
FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/gateway .

EXPOSE 8081
EXPOSE 8082

CMD ["./gateway"]
