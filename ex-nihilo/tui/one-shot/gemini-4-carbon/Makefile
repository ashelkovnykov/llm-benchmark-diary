BINARY_NAME=sql-navigator
BIN_DIR=./bin
DB_DIR=./db
CMD_PATH=./cmd/main.go

.PHONY: all build run fmt vet tidy clean clean-db

all: fmt vet build

$(BIN_DIR):
	mkdir -p $(BIN_DIR)

$(DB_DIR):
	mkdir -p $(DB_DIR)

tidy:
	go mod tidy

fmt:
	go fmt ./...

vet:
	go vet ./...

build: $(BIN_DIR)
	go build -o $(BIN_DIR)/$(BINARY_NAME) $(CMD_PATH)

run: build $(DB_DIR)
	$(BIN_DIR)/$(BINARY_NAME)

clean:
	rm -rf $(BIN_DIR)

clean-db:
	rm -rf $(DB_DIR)/*.db
