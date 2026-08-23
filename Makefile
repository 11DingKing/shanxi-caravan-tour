build:
	go build ./...
test:
	go test ./... -count=1
race:
	go test -race ./... -count=1
run:
	go run ./cmd/server
