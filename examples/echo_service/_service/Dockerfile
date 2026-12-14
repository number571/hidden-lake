# Build
FROM --platform=linux/amd64 golang:1.26-alpine AS builder

WORKDIR /go-peer

ENV GOTOOLCHAIN=local

COPY go.mod go.sum ./
RUN go mod download

COPY ./ ./
RUN go build -o service ./examples/echo_service/_service

# Run
FROM --platform=linux/amd64 alpine:latest

WORKDIR /go-peer

COPY --from=builder /go-peer/service ./service

CMD ./service
