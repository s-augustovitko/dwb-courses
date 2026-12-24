.PHONY: all
all: tools deps lint migrate_up run

DOCKER=podman

COMPOSE=$(CURDIR)/local/compose.yaml
DB_FILE_PATH=$(CURDIR)/local/db_data
DB_FILE=${DB_FILE_PATH}/main.db

include deploy.mk

.PHONY: tools
tools: ## Install development and migration tools
	@mise install
	@uv tool install ansible-core==2.22.1 --with passlib==1.9.6 --with bcrypt==5.1.0

.PHONY: deps
deps: ## Downloads dependencies and generates db files with sqlc
	@go mod tidy
	@sqlc generate
	@cd web && bun i

.PHONY: run
run: ## Runs the project's services or specific $SERVICE
	@${DOCKER} compose -f ${COMPOSE} up --build -d  $(SERVICE)

.PHONY: fix
fix: ## Regenerates the sqlc code and formats the Go and web code
	@sqlc generate
	@golangci-lint fmt
	@cd web && bun run fix

.PHONY: check
check: lint build test ## Runs exactly what CI runs: lint, build and tests

.PHONY: lint
lint: ## Runs the linters and checks without changing files
	@sqlc vet
	@go vet ./...
	@golangci-lint run
	@golangci-lint fmt --diff
	@cd web && bun run lint
	@infra/scripts/check-version.sh
	@infra/scripts/check-resources.sh

.PHONY: build
build: ## Builds the API and the web app
	@CGO_ENABLED=1 go build ./...
	@cd web && bun run build

.PHONY: test
test: ## Runs the Go tests with the race detector and the web tests
	@CGO_ENABLED=1 go test -race ./...
	@cd web && bun run test

.PHONY: migrate_up
migrate_up: ## Applies the River and app migrations to the local database
	@mkdir -p ${DB_FILE_PATH}
	@CGO_ENABLED=1 go run -ldflags "-X main.version=$(shell cat VERSION)" ./cmd -migrate ${DB_FILE}

.PHONY: clean
clean: ## Stops the current $COMPOSE services
	@echo "Stopping and removing this project's containers and networks"
	@${DOCKER} compose -f ${COMPOSE} down

.PHONY: clean_all
clean_all: ## Cleans everything $DOCKER related, not only this project
	@echo "Stopping and pruning docker resources (with images)"
	@${DOCKER} compose -f ${COMPOSE} down --rmi all --volumes --remove-orphans
	@${DOCKER} system prune -a -f --volumes
	@${DOCKER} builder prune --all --force

.PHONY: logs
logs: ## Tails the docker $SERVICE logs
ifdef SERVICE
		@${DOCKER} compose -f ${COMPOSE} logs -f --tail=400 $(SERVICE)
else
		@echo "Please define SERVICE environment/make variable. Example:"
		@echo
		@echo "SERVICE=web make logs"
		@echo
		@echo "-- or --"
		@echo
		@echo "make logs SERVICE=web"
		@echo
endif

.PHONY: exec
exec: ## Executes into the docker $SERVICE pod
ifdef SERVICE
		@${DOCKER} compose -f ${COMPOSE} exec $(SERVICE) /bin/sh
else
		@echo "Please define SERVICE environment/make variable. Example:"
		@echo
		@echo "SERVICE=web make exec"
		@echo
		@echo "-- or --"
		@echo
		@echo "make exec SERVICE=web"
		@echo
endif

.PHONY: help
help: ## Runs the help command showing all make commands available
	@echo "Available commands:"
	@grep -h -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  %-20s %s\n", $$1, $$2}'
