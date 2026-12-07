.PHONY: all build run fmt vet tidy clean

BIN := bin/sqltui

all: build

build:
	@mkdir -p bin
	go build -o $(BIN) ./cmd

run: build
	./$(BIN)

fmt:
	go fmt ./...

vet:
	go vet ./...

tidy:
	go mod tidy

clean:
	rm -rf bin
