.PHONY: build run test clean

build:
	go build -o damnaudit ./cmd/damnaudit

run:
	go run ./cmd/damnaudit all ./examples/sample-evidence --baseline fedramp-moderate --output results

test:
	go test ./...

vet:
	go vet ./...

vuln:
	go run golang.org/x/vuln/cmd/govulncheck@v1.1.4 ./...

clean:
	go clean
