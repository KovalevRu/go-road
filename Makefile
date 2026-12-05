.PHONY: fmt vet test race lint

fmt:
	gofmt -s -w .

vet:
	go vet ./...

test:
	go test -count=1 ./...

race:
	go test -race -count=1 ./...

lint:
	golangci-lint run ./...
