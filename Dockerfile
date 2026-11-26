# Stage 1: build the binary
FROM golang:1.27-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api

# Stage 2: small runtime image
FROM alpine:3.20
RUN adduser -D -u 10001 appuser
COPY --from=builder /bin/api /usr/local/bin/api

USER appuser
EXPOSE 8080
CMD ["api"]