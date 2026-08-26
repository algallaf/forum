FROM golang:1.25 AS builder

# Install tools needed for SQLite
RUN apt-get update && apt-get install -y gcc libc6-dev

WORKDIR /app

# Copy Go dependency files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy the project
COPY . .

# Build the Go app for Linux
RUN CGO_ENABLED=1 GOOS=linux go build -o forum .

# --- Run stage ---
FROM debian:bookworm-slim

# Install libraries needed to run the app
RUN apt-get update && apt-get install -y ca-certificates libsqlite3-0 && rm -rf /var/lib/apt/lists/*

# Set working directory
WORKDIR /app

# Copy the built app
COPY --from=builder /app/forum .

COPY --from=builder /app/templates ./templates

COPY --from=builder /app/static ./static

COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

# Start the app
CMD ["./forum"]