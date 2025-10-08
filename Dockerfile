# Use the official Go image
FROM golang:1.24 AS builder

# Set working directory inside the container
WORKDIR /app

# Copy Go modules and download dependencies
COPY go.mod go.sum .env ./
RUN go mod download

# Copy the source code
COPY . .

# Build the Go app with static linking
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o main .

# Use a smaller image for deployment
FROM alpine:latest

# Install necessary dependencies
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the built app from the builder stage
COPY --from=builder /app/main .

# Give execution permission (if needed)
RUN chmod +x main

# Expose the app port
EXPOSE 8080

# Start the Go app
CMD ["./main"]
