.PHONY: build run test lint fmt clean

build:
	go build -o bin/shortener ./cmd/server

run:
	go run ./cmd/server

test:
	go test -race -v -cover ./...

lint:
	@test -z "$$(gofmt -l .)" || (echo "Run gofmt -s -w ." && exit 1)
	go vet ./...

fmt:
	gofmt -s -w .

clean:
	rm -rf bin/ coverage.out
