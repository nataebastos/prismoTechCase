DOCKER_CMD := $(shell docker ps >/dev/null 2>&1 || echo "sudo ")
COMPOSE = $(DOCKER_CMD)docker compose

all: generate test run
run:
	$(COMPOSE) up --build
up:
	$(COMPOSE) up --build -d
down:
	$(COMPOSE) down
test:
	go test -tags= ./... -cover -coverprofile=coverage.out
integration-test:
	go test -tags=integration ./... -cover -coverprofile=coverage-integration.out
generate:
	go generate ./...
