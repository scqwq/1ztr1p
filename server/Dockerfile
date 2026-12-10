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

# ============ 12306 MCP Dependencies ============
FROM node:24-alpine AS rail-deps

WORKDIR /rail-mcp
COPY server/mcp/12306/.npmrc server/mcp/12306/package.json server/mcp/12306/package-lock.json ./
RUN npm ci --omit=dev --no-audit --no-fund

# ============ Runtime Stage ============
FROM node:24-alpine

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Copy the binary
COPY --from=builder /build/1ztrip-server ./server
COPY --from=rail-deps /rail-mcp/node_modules ./mcp/12306/node_modules

# Copy .env.example as a reference (real .env should be mounted at runtime)
COPY .env.example .

EXPOSE 18080

ENTRYPOINT ["./server"]
