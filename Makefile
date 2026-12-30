.PHONY: test lint check sdk-test

test:
	go test -race ./...

lint:
	go vet ./...
	test -z "$$(gofmt -l .)"

sdk-test:
	cd packages/sdk && npm install && npm test

check: test lint sdk-test
