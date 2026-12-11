.PHONY: build run test

build:
	@go build -o bin/dz-confa ./src

run: build
	@./bin/dz-confa

test:
	go test ./...
