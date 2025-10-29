# Minimal Makefile
.PHONY: build run

build:
	go build ./...

run:
	go run ./cmd/server
