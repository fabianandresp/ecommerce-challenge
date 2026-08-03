FROM golang:1.24-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /app/ecommerce-api \
    ./cmd/api

FROM alpine:3.22

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /app/ecommerce-api ./ecommerce-api

RUN mkdir -p /app/data

ENV APP_NAME=ecommerce-challenge
ENV APP_VERSION=1.0.0
ENV ENVIRONMENT=production
ENV PORT=8080
ENV DATABASE_PATH=/app/data/ecommerce.db
ENV ALLOWED_ORIGIN=http://localhost:5173

EXPOSE 8080

CMD ["./ecommerce-api"]