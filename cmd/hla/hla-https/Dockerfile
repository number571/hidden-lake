# Build
FROM --platform=linux/amd64 golang:1.26-alpine AS builder

WORKDIR /hidden-lake/bin

ENV GOTOOLCHAIN=local

COPY go.mod go.sum ./
RUN go mod download

COPY ./ ./
RUN go build -o hla-https ./cmd/hla/hla-https

# Run
FROM --platform=linux/amd64 alpine:latest

WORKDIR /hidden-lake/bin

COPY --from=builder /hidden-lake/bin/hla-https ./hla-https
RUN mkdir -p /hidden-lake/etc

ENV SERVICE_NETWORK=""
ENV SERVICE_PATH="/hidden-lake/etc"

CMD ./hla-https --path "${SERVICE_PATH}" --network "${SERVICE_NETWORK}"
