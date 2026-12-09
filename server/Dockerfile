# ============ Build Stage ============
FROM golang:1.25.5-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /build/server

# Copy dependency files first for caching
COPY server/go.mod server/go.sum ./
COPY web/go.mod /build/web/go.mod
RUN go mod download

# Copy all source code and build
COPY server/ .
COPY web/ /build/web/
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /build/1ztrip-server .

# ============ Runtime Stage ============
FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata nodejs npm

WORKDIR /app

# Copy the binary
COPY --from=builder /build/1ztrip-server ./server

# Copy .env.example as a reference (real .env should be mounted at runtime)
COPY .env.example .

EXPOSE 18080

ENTRYPOINT ["./server"]
