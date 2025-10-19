FROM golang:1.25.3-alpine3.22 AS build

WORKDIR /app

# Add Go modules and install dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the Go binary
RUN go build -o server .

# Final stage: create a minimal image with the binary
FROM alpine:3.22

WORKDIR /app

# Copy the binary from the build stage
COPY --from=build /app/server .

# Expose the app port
EXPOSE 8080

# Run the Go app
CMD ["./server"]
