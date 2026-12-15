test: gen-templates
	go test ./...
.PHONY: test

cover: gen-templates
	go test ./... -coverprofile=c.out
.PHONY: cover

cover-html: cover
	go tool cover -html=c.out
.PHONY: cover-html

build: gen-templates
	mkdir -p ./bin
	go build -o ./bin ./cmd/lessons-planner-webapp
.PHONY: build

tidy:
	go mod tidy
.PHONY: tidy

run-webapp: build
	./bin/lessons-planner-webapp
.PHONY: run-webapp

lint:
	golangci-lint run
.PHONY: lint

migrate-up:
	go tool goose up
.PHONY: migrate-up

migrate-down:
	go tool goose down
.PHONY: migrate-down

migrate-reset:
	go tool goose reset
.PHONY: migrate-reset

migrate-status:
	go tool goose status
.PHONY: migrate-status

migrate-create:
	$(if $(NAME),,$(error Variable NAME is not set))
	go tool goose create $(NAME) sql
.PHONY: migrate-create

run-db:
	docker compose up -d -y --wait
.PHONY: run-db

stop-db:
	docker compose down
.PHONY: stop-db

gen-queries:
	go tool sqlc generate
.PHONY: gen-queries

gen-templates:
	go tool templ generate
.PHONY: gen-templates

reset-dev-db: check-reset-allowed migrate-reset migrate-up
	go tool goose -dir ./seed -no-versioning up
.PHONY: reset-dev-db

check-reset-allowed:
	$(if $(RESET_ALLOWED),,$(error Reset is not allowed))
.PHONY: check-reset-allowed
