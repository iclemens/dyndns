# Build stage
FROM golang:1-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server

# Runtime stage
FROM alpine:3

WORKDIR /app

COPY --from=builder /app/server .

# nobody
USER 65534:65534

EXPOSE 8080

ENTRYPOINT ["./server"]
