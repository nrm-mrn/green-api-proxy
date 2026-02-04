# Multi-stage build for a minimal runtime image
FROM golang:1.23-alpine AS builder

WORKDIR /src
RUN apk add --no-cache git ca-certificates

# Cache modules
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source
COPY . .

# Build the app
ENV CGO_ENABLED=0
RUN go build -ldflags="-s -w" -o /app/app .

# Final runtime image
FROM alpine:3.20

# Add CA certificates for outbound HTTPS
RUN apk add --no-cache ca-certificates && adduser -D -H -u 10001 appuser

WORKDIR /app
COPY --from=builder /app/app /app/app

ENV PORT=8080
EXPOSE 8080

USER appuser

ENTRYPOINT ["/app/app"]
