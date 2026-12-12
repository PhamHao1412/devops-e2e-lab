# Stage 1: Build static Go binary
FROM golang:1.24-alpine AS builder

WORKDIR /src

# Copy go.mod first to leverage Docker layer cache
COPY go.mod ./
RUN go mod download

COPY main.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/app .

# Stage 2: Minimal runtime image with non-root user
FROM alpine:3.21

RUN apk --no-cache add ca-certificates curl \
    && addgroup -S appgroup \
    && adduser -S appuser -G appgroup

WORKDIR /app
COPY --from=builder /out/app /app/app

USER appuser

EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
  CMD curl -fsS http://localhost:8080/healthz || exit 1

ENTRYPOINT ["/app/app"]
