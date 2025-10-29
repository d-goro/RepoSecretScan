FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o secret-scan ./cmd/secret-scan

FROM alpine:3.20
WORKDIR /app
RUN adduser -D appuser
USER appuser
COPY --from=builder /app/secret-scan /app/secret-scan
COPY --from=builder /app/secret-config.yml /app/secret-config.yml
ENTRYPOINT ["/app/secret-scan"]
