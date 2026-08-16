# Build stage
FROM golang:1.23-alpine AS builder

RUN apk add --no-cache nodejs npm git

WORKDIR /app
COPY . .

# Build dashboard
WORKDIR /app/dashboard
RUN npm ci && npm run build

# Build Go binary
WORKDIR /app
RUN go build -o arachne ./cmd/

# Runtime stage
FROM alpine:3.20

RUN apk add --no-cache ca-certificates chromium curl && \
    addgroup -S arachne && adduser -S arachne -G arachne && \
    mkdir -p /app/data && chown -R arachne:arachne /app

WORKDIR /app
COPY --from=builder --chown=arachne:arachne /app/arachne .

USER arachne

ENV ARACHNE_PORT=8090
EXPOSE 8090

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
  CMD curl -f http://localhost:8090/api/v1/health || exit 1

VOLUME ["/app/data"]

ENTRYPOINT ["./arachne"]
CMD ["--port", "8090", "--db-path", "/app/data/arachne.db"]
