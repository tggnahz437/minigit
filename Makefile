.PHONY: build test vet fmt coverage check clean

build:
	go build -o minigit .

test:
	go test -count=1 ./...

vet:
	go vet ./...

fmt:
	go fmt ./...

coverage:
	go test -count=1 -coverprofile=coverage.out ./...

check: vet test build

clean:
	rm -f minigit coverage.out