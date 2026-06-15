VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_DIR = bin
BINARY = $(BUILD_DIR)/logdash

.PHONY: all build run dev docker-build test clean frontend

all: frontend build

frontend:
	cd web && npm ci && npm run build

build: frontend
	CGO_ENABLED=0 go build -ldflags="-s -w -X main.version=$(VERSION)" -o $(BINARY) ./cmd/logdash

dev:
	cd web && npm run dev &
	LOGDASH_DEV_PROXY=http://localhost:5173 go run ./cmd/logdash

run: build
	$(BINARY)

docker-build:
	docker build -t logdash:latest .

test:
	CGO_ENABLED=0 go test ./internal/... -v -count=1

clean:
	rm -rf $(BUILD_DIR) web/dist web/node_modules data
