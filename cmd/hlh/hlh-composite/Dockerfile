# Build
FROM --platform=linux/amd64 golang:1.26-alpine AS builder

WORKDIR /hidden-lake/bin

ENV GOTOOLCHAIN=local

COPY go.mod go.sum ./
RUN go mod download

COPY ./ ./
RUN go build -o hlh-composite ./cmd/hlh/hlh-composite

# Run
FROM --platform=linux/amd64 alpine:latest

WORKDIR /hidden-lake/bin

COPY --from=builder /hidden-lake/bin/hlh-composite ./hlh-composite
RUN mkdir -p /hidden-lake/etc

ENV SERVICE_NETWORK=""
ENV SERVICE_PATH="/hidden-lake/etc"

CMD ./hlh-composite --path "${SERVICE_PATH}" --network "${SERVICE_NETWORK}"
