# --- Stage 1: build a static binary ---
FROM golang:1.22-alpine AS builder
WORKDIR /app

# Copy dependency manifests first and download deps BEFORE copying source.
# Docker caches layers by content hash — if go.mod/go.sum don't change,
# this layer is reused even when main.go changes, so rebuilds are fast.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO_ENABLED=0 produces a fully static binary with no libc dependency —
# required for it to run standalone on the minimal Stage 2 base below.
RUN CGO_ENABLED=0 GOOS=linux go build -o /server .

# --- Stage 2: minimal runtime image ---
FROM alpine:3.20
RUN apk add --no-cache ca-certificates wget
COPY --from=builder /server /server

# this HEALTHCHECK output will be received by (docker-daemon), which show either it's:
# (healthy || unhealthy) in STATUS of (docker ps)
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/healthz || exit 1

EXPOSE 8080
CMD ["/server"]