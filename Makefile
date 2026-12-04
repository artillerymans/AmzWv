VERSION ?= 1.0.0
BINARY  := amzwv
LDFLAGS := -s -w -X github.com/artillerymans/amzwv/internal/version.Version=$(VERSION)

.PHONY: all build run test vet fmt check vendor dist clean

all: build

build:
	CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags "$(LDFLAGS)" -o $(BINARY) ./cmd/amzwv

run:
	go run ./cmd/amzwv

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -l .

check: vet test

vendor:
	go mod vendor

dist: vendor
	rm -rf dist && mkdir -p dist/amzwv-$(VERSION)
	tar --exclude=./.git --exclude=./dist --exclude=./tmpdump --exclude=./amzwv -cf - . | tar -C dist/amzwv-$(VERSION) -xf -
	tar -C dist -czf dist/amzwv-$(VERSION).tar.gz amzwv-$(VERSION)

clean:
	rm -f $(BINARY)
	rm -rf dist
