FROM golang:1.20-alpine AS builder
RUN apk add --no-cache git
WORKDIR /src
COPY go.mod go.sum* ./
RUN go env -w GOPROXY=https://proxy.golang.org
COPY . .
WORKDIR /src/server
RUN go build -o /usr/local/bin/chat-server .

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=builder /usr/local/bin/chat-server /usr/local/bin/chat-server
ENV REDIS_ADDR=redis:6379
EXPOSE 9876
ENTRYPOINT ["/usr/local/bin/chat-server"]
