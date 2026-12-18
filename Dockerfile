# Stage 1: Build React + TypeScript frontend
FROM node:20-alpine AS frontend-builder

WORKDIR /app/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund

COPY frontend/ ./
RUN npm run build

# Stage 2: Build Go backend binary
FROM golang:1.22-alpine AS backend-builder

WORKDIR /app/backend
COPY backend/go.mod ./
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/calculator ./cmd/server

# Stage 3: Minimal production runtime serving UI and REST API
FROM alpine:3.20

RUN adduser -D -u 10001 appuser

WORKDIR /app
COPY --from=backend-builder /out/calculator /app/calculator
COPY --from=frontend-builder /app/frontend/dist /app/static

ENV HOST="" \
    PORT="8080" \
    STATIC_DIR="/app/static" \
    CORS_ALLOWED_ORIGIN="*"

USER appuser
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- "http://127.0.0.1:${PORT:-8080}/api/health" >/dev/null 2>&1 || exit 1

ENTRYPOINT ["/app/calculator"]
