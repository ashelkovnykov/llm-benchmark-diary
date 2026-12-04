BINARY  := sqlnav
BIN_DIR := bin
CMD     := ./cmd
GO      ?= go

.DEFAULT_GOAL := help
.PHONY: help tidy fmt vet test build run clean

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-8s %s\n", $$1, $$2}'

tidy: ## Resolve and download dependencies
	$(GO) mod tidy

fmt: ## Format all Go source
	$(GO) fmt ./...

vet: ## Run go vet
	$(GO) vet ./...

test: ## Run tests
	$(GO) test ./...

build: ## Build the binary into ./bin/
	@mkdir -p $(BIN_DIR)
	$(GO) build -o $(BIN_DIR)/$(BINARY) $(CMD)

run: build ## Build and run the binary
	./$(BIN_DIR)/$(BINARY)

clean: ## Remove build artifacts
	rm -rf $(BIN_DIR)
	$(GO) clean
