# --- Build Stage ---
FROM golang:1.22-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates

WORKDIR /app

# Copy dependency files and download
COPY go.mod ./
RUN go mod download

# Copy application sources
COPY . .

# Build statically linked binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o go-mxcheck main.go

# --- Production Stage ---
FROM alpine:3.19

# Add CA certificates (needed for secure network lookups if extending to SSL/TLS)
# and zoneinfo for timezones
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Copy the compiled binary from the builder
COPY --from=builder /app/go-mxcheck .

# Expose port for HTTP API
EXPOSE 8080

# Run the API server by default
ENTRYPOINT ["./go-mxcheck"]
CMD ["serve", "8080"]
