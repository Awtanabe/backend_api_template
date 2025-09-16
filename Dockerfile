# Base stage
FROM golang:1.25-alpine AS base

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

# Development stage
FROM base AS development

RUN go install github.com/air-verse/air@latest

COPY . .
RUN mkdir -p tmp

EXPOSE 8080

CMD ["air", "-c", ".air.toml"]

# Builder stage
FROM base AS builder

COPY . .
RUN go build -o main .

# Production stage
FROM alpine:latest AS production

WORKDIR /root/

COPY --from=builder /app/main .

EXPOSE 8080

CMD ["./main"]