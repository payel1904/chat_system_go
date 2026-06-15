FROM golang:1.20-alpine AS builder
RUN apk add --no-cache git
WORKDIR /src
COPY go.mod go.sum* ./
RUN go env -w GOPROXY=https://proxy.golang.org
COPY . .
WORKDIR /src/client
RUN go build -o /usr/local/bin/chat-client .

FROM alpine:3.18
RUN apk add --no-cache ca-certificates
COPY --from=builder /usr/local/bin/chat-client /usr/local/bin/chat-client
ENTRYPOINT ["/usr/local/bin/chat-client"]
