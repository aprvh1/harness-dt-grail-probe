# Stage 1: build the static binary
FROM golang:1.25-alpine AS builder

WORKDIR /app
COPY go.mod ./
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o probe .

# Stage 2: minimal runtime (~10MB)
FROM alpine:3.20

RUN apk --no-cache add ca-certificates \
    && adduser -D -u 10001 probe

COPY --from=builder /app/probe /usr/local/bin/probe

# Run as an unprivileged user — the probe needs no root, and shared clusters
# often reject root containers via Pod Security Standards / admission policy.
USER 10001:10001

ENTRYPOINT ["/usr/local/bin/probe"]
