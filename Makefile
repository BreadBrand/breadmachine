.PHONY: build test vet fmt check deploy

build:
	go build ./...

test:
	go test ./...

vet:
	go vet ./...

fmt:
	go fmt ./...

check: fmt vet test

deploy: check
	./deploy-api.sh
