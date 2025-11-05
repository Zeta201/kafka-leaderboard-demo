# =========================
# Makefile for leaderboard-system
# =========================

# Environment
ENV_FILE=.env

# Services
GO_SERVICES=./cmd/game-service ./cmd/leaderboard-updater ./cmd/api

# Default target
.PHONY: all
all: help

# =========================
# Commands
# =========================

# Run everything: optionally bring up docker compose and start Go services
.PHONY: run
run:
ifdef UP
	@echo "Bringing up Docker Compose..."
	docker compose up -d
endif
	@echo "Running Go services..."
	@for service in $(GO_SERVICES); do \
		echo "Starting $$service..."; \
		go run $$service & \
	done
	@wait

# Stop Docker Compose
.PHONY: down
down:
	docker compose down

# Build Go services
.PHONY: build
build:
	@for service in $(GO_SERVICES); do \
		echo "Building $$service..."; \
		go build -o ./bin/$$(basename $$service) $$service; \
	done

.PHONY: stop
stop:
	@echo "Stopping Go services..."
	-@pkill -f 'go run ./cmd/' || true
	-@pkill -f './bin/api' || true
	
# Clean binaries and release ports
.PHONY: clean
clean: stop
	@echo "Stopping Docker Compose (if running)..."
	docker compose down
	@echo "Removing binaries..."
	rm -rf ./bin/*
	@echo "Clean complete."


# Help
.PHONY: help
help:
	@echo "Usage:"
	@echo "  make run [UP=1]     # Run Go services, optionally bring up Docker Compose"
	@echo "  make down           # Stop Docker Compose"
	@echo "  make build          # Build Go services"
	@echo "  make clean          # Remove binaries"
