BINARY := quote

.PHONY: build run test vet fmt install

build:
	CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o bin/$(BINARY) .

run:
	go run .

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

install:
	./deploy/install.sh
