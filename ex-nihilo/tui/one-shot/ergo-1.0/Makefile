BINARY := bin/dbbrowser

.PHONY: all build run fmt tidy clean

all: build

fmt:
	go fmt ./...

tidy:
	go mod tidy

build: tidy
	@mkdir -p bin
	go build -o $(BINARY) ./cmd

run: build
	./$(BINARY)

clean:
	rm -rf bin
