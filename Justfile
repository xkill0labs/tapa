# general dev commands for tapa

default: build

build:
	go build -o tapa ./cmd/tapa

install:
	go install ./cmd/tapa

run *args: build
	./tapa {{args}}

demo *args: build
	./tapa --demo {{args}}

test:
	go test -race -count=1 ./...

lint:
	go vet ./...
	golangci-lint run

fmt:
	gofmt -w .

gen-demo:
	./scripts/gen-demo.sh

release-build:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o dist/tapa-linux-amd64 ./cmd/tapa
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o dist/tapa-linux-arm64 ./cmd/tapa
	cd dist && sha256sum tapa-* > checksums.txt

clean:
	rm -rf tapa dist
