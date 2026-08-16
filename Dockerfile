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

RUN apk add --no-cache ca-certificates chromium

WORKDIR /app
COPY --from=builder /app/arachne .

ENV ARACHNE_PORT=8090
EXPOSE 8090

VOLUME ["/app/data"]

ENTRYPOINT ["./arachne"]
CMD ["--port", "8090", "--db-path", "/app/data/arachne.db"]
