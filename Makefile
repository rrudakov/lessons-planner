test:
	go test ./... -v
.PHONY: test

c.out:
	go test ./... -v -coverprofile=c.out
.PHONY: c.out

cover-html: c.out
	go tool cover -html=c.out
.PHONY: cover-html


run-webapp:
	go run ./cmd/lessons-planner-webapp
.PHONY: run-webapp
