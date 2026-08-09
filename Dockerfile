# --- Build stage ---
FROM golang:1.22-bullseye AS builder

# go-sqlite3 uses cgo, so we need gcc + libc headers in the build stage
RUN apt-get update && apt-get install -y gcc libc6-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 GOOS=linux go build -o forum .

FROM debian:bullseye-slim

RUN apt-get update && apt-get install -y ca-certificates libsqlite3-0 && rm -rf /var/lib/apt/lists/*

WORKDIR /app

COPY --from=builder /app/forum .
COPY --from=builder /app/templates ./templates

EXPOSE 8080

CMD ["./forum"]
