# Stage 1: build the static binary
FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod ./
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o probe .

# Stage 2: minimal runtime (~10MB)
FROM alpine:3.20

RUN apk --no-cache add ca-certificates

WORKDIR /root/
COPY --from=builder /app/probe .

ENTRYPOINT ["./probe"]
