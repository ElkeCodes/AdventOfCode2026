DAY ?= 1

.PHONY: test test-day cover run fmt vet check

test:
	go test ./...

test-day:
	go test -v ./days/day$(shell printf '%02d' $(DAY))

cover:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

run:
	go run .

fmt:
	gofmt -w main.go days

vet:
	go vet ./...

check: vet
	go test -race ./...