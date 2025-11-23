# Build stage
FROM golang:latest AS builder
WORKDIR /app

# Copy go.mod
COPY go.mod ./
RUN go mod download

# Copy project files
COPY . .

# Build binary into a known directory
RUN mkdir -p /app/bin \
    && go build -o /app/bin/snowflake main.go

# Runtime stage
FROM debian:stable-slim
WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/bin/snowflake .

# Ensure binary is executable
RUN chmod +x ./snowflake

EXPOSE 8080
CMD ["./snowflake"]
