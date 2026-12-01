.PHONY: all build test fuzz fmt vet clean

all: build

build:
	go build -o bin/t2b ./cmd/t2b
	go build -o bin/b2t ./cmd/b2t

test:
	go test -race ./...

fuzz:
	go test -fuzz=FuzzDecodeMatchesModel -fuzztime=30s ./internal/convert
	go test -fuzz=FuzzEncodeRoundTrip -fuzztime=30s ./internal/convert

fmt:
	gofmt -s -w .

vet:
	go vet ./...

clean:
	rm -rf bin dist
