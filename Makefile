.PHONY: lint test

VERSION ?= dev

lint:
	go vet ./...

test: 
	go test -cover ./...
