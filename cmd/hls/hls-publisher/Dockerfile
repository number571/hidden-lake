# Build
FROM --platform=linux/amd64 golang:1.26-alpine AS builder

WORKDIR /hidden-lake/bin

ENV GOTOOLCHAIN=local

COPY go.mod go.sum ./
RUN go mod download

COPY ./ ./
RUN go build -o hls-publisher ./cmd/hls/hls-publisher

# Run
FROM --platform=linux/amd64 alpine:latest

WORKDIR /hidden-lake/bin

COPY --from=builder /hidden-lake/bin/hls-publisher ./hls-publisher
RUN mkdir -p /hidden-lake/etc

ENV SERVICE_PATH="/hidden-lake/etc"

CMD ./hls-publisher --path "${SERVICE_PATH}" 
