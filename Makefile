.PHONY: all build run clean tidy

all: build

build:
	go build -o bin/polycat ./cmd/polycat

run: build
	./bin/polycat listen

dev:
	go run ./cmd/polycat listen

tidy:
	go mod tidy

clean:
	rm -f bin/polycat
	go clean
