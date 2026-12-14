# Build
FROM --platform=linux/amd64 golang:1.26-alpine AS builder

WORKDIR /hidden-lake/bin

ENV GOTOOLCHAIN=local

COPY go.mod go.sum ./
RUN go mod download

COPY ./ ./
RUN go build -o hls-filesharer ./cmd/hls/hls-filesharer

# Run
FROM --platform=linux/amd64 alpine:latest

WORKDIR /hidden-lake/bin

COPY --from=builder /hidden-lake/bin/hls-filesharer ./hls-filesharer
RUN mkdir -p /hidden-lake/etc

ENV SERVICE_PATH="/hidden-lake/etc"

CMD ./hls-filesharer --path "${SERVICE_PATH}" 
