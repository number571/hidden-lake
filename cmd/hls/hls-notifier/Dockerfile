# Build
FROM --platform=linux/amd64 golang:1.26-alpine AS builder

WORKDIR /hidden-lake/bin

ENV GOTOOLCHAIN=local

COPY go.mod go.sum ./
RUN go mod download

COPY ./ ./
RUN go build -o hls-notifier ./cmd/hls/hls-notifier

# Run
FROM --platform=linux/amd64 alpine:latest

WORKDIR /hidden-lake/bin

COPY --from=builder /hidden-lake/bin/hls-notifier ./hls-notifier
RUN mkdir -p /hidden-lake/etc

ENV SERVICE_PATH="/hidden-lake/etc"

CMD ./hls-notifier --path "${SERVICE_PATH}" 
