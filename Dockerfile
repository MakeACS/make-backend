# Dev stage
FROM golang:1.26 AS dev
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
CMD ["go", "run", "./cmd/make-backend"]

# Build Stage
FROM golang:1.26 AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /make-backend ./cmd/make-backend

# Run Stage
FROM alpine:latest
RUN apk add --no-cache ca-certificates

WORKDIR /app/
COPY --from=builder /make-backend .

EXPOSE 8080
CMD ["./make-backend"]