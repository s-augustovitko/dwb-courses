# Any failing command fails its target, also inside a loop or a pipe.
SHELL := /bin/bash
.SHELLFLAGS := -euo pipefail -c

.PHONY: all
all: tools deps lint migrate_up run

DOCKER ?= podman

COMPOSE=$(CURDIR)/local/compose.yaml
DB_FILE_PATH=$(CURDIR)/local/db_data
DB_FILE=${DB_FILE_PATH}/main.db

# Tag of the images make images makes; CI_TAG lets two runs share a machine without clobbering.
CI_TAG ?= ci
BUILD_DATE := $(shell date +%F)
TRIVY_FLAGS := --severity HIGH,CRITICAL --exit-code 1
SHELL_SCRIPTS := infra/scripts/check-deploy-env.sh infra/scripts/check-resources.sh infra/scripts/check-resources.test.sh infra/scripts/check-version.sh
DOCKERFILES := infra/Dockerfile infra/Dockerfile.web local/Dockerfile.server local/Dockerfile.web
PLAYBOOKS := $(filter-out infra/ansible/inventory.yml,$(wildcard infra/ansible/*.yml))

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
check: lint test images ## Runs exactly what CI runs: lint, tests, image builds and scans

.PHONY: lint
lint: lint-go ## Runs the linters and checks without changing files
	@cd web && bun run lint

.PHONY: lint-go
lint-go: ## Runs everything make lint runs except the web linters
	@go vet ./...
	@golangci-lint run
	@golangci-lint fmt --diff
	@infra/scripts/check-version.sh
	@infra/scripts/check-resources.test.sh
	@infra/scripts/check-resources.sh

	@actionlint
	@gitleaks git --config .gitleaks.toml --redact --no-banner
	@gitleaks dir --config .gitleaks-dir.toml --redact --no-banner
	@govulncheck ./...
	@osv-scanner scan source --config=osv-scanner.toml --lockfile=go.mod --lockfile=web/bun.lock

	@shellcheck $(SHELL_SCRIPTS)
	@hadolint $(DOCKERFILES)

	@ansible-lint infra/ansible
	@for playbook in $(PLAYBOOKS); do ANSIBLE_CONFIG=infra/ansible/ansible.cfg ansible-playbook --syntax-check "$$playbook"; done

.PHONY: build
build: ## Builds the API and the web app
	@CGO_ENABLED=1 go build ./...
	@cd web && bun run build

.PHONY: images
images: ## Builds and scans the images
	@cd web && bun run build
	@${DOCKER} build --build-arg BUILD_DATE=$(BUILD_DATE) --build-arg VERSION=$(shell cat VERSION) -f infra/Dockerfile -t localhost/dwb-courses-api:$(CI_TAG) .
	@${DOCKER} build --build-arg BUILD_DATE=$(BUILD_DATE) -f infra/Dockerfile.web -t localhost/dwb-courses-web:$(CI_TAG) .
	@trivy image --image-src ${DOCKER} $(TRIVY_FLAGS) localhost/dwb-courses-api:$(CI_TAG)
	@trivy image --image-src ${DOCKER} $(TRIVY_FLAGS) --ignorefile .github/trivyignore localhost/dwb-courses-web:$(CI_TAG)

.PHONY: clean-images
clean-images:
	-@${DOCKER} rmi localhost/dwb-courses-api:$(CI_TAG) localhost/dwb-courses-web:$(CI_TAG) >/dev/null 2>&1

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
