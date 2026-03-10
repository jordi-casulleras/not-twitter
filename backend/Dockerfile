FROM golang:1.24-alpine

WORKDIR /app

# In development, we mount the volume and run go run directly.
# This prevents needing Go installed on the host machine.
CMD go mod tidy && go run cmd/api/main.go
