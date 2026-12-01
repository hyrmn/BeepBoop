.PHONY: all build test fmt vet clean

all: build

build:
	go build -o bin/t2b ./cmd/t2b
	go build -o bin/b2t ./cmd/b2t

test:
	go test -race ./...

fmt:
	gofmt -s -w .

vet:
	go vet ./...

clean:
	rm -rf bin dist
