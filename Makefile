test:
	go test ./... -v
.PHONY: test

cover:
	go test ./... -v -coverprofile=c.out
.PHONY: cover

cover-html: cover
	go tool cover -html=c.out
.PHONY: cover-html

build:
	mkdir -p ./bin
	go build -o ./bin ./cmd/lessons-planner-webapp
.PHONY: build

run-webapp: build
	./bin/lessons-planner-webapp
.PHONY: run-webapp

lint:
	golangci-lint run
.PHONY: lint
