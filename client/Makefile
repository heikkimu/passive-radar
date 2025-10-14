# Audio Recording System Makefile

.PHONY: build test clean run help

# Default target
help:
	@echo "Available targets:"
	@echo "  build    - Build the application"
	@echo "  test     - Run all tests"
	@echo "  coverage    - Run tests with coverage"
	@echo "  clean    - Clean build artifacts and generated files"
	@echo "  run      - Run the application"
	@echo "  deps     - Install dependencies"

# Build the application
build:
	go build -o client .

# Run all tests
test:
	go test ./...

# Run tests with coverage
coverage:
	go test ./... -cover -coverprofile=./coverage.out

# Clean generated files
clean:
	rm -f client
	rm -f audio_samples_*.wav
	rm -f *.log

# Run the application
run: build
	./client

# Install dependencies
deps:
	go mod tidy
	go mod download