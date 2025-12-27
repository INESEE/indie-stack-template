COMPOSE = docker compose

.PHONY: up up-d down logs ps rebuild migrate migrate-down tidy help

help:
	@echo "Common commands:"
	@echo "  make up           - build and start all services (foreground)"
	@echo "  make up-d         - build and start in detached mode"
	@echo "  make down         - stop and remove services"
	@echo "  make logs         - follow logs for all services"
	@echo "  make ps           - show container status"
	@echo "  make rebuild      - force rebuild images and start"
	@echo "  make migrate      - run migrations (up) via migrate service"
	@echo "  make migrate-down - rollback one migration step"
	@echo "  make tidy         - run go mod tidy in server/"

up:
	$(COMPOSE) up --build

up-d:
	$(COMPOSE) up --build -d

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f

ps:
	$(COMPOSE) ps

rebuild:
	$(COMPOSE) build --no-cache
	$(COMPOSE) up

migrate:
	$(COMPOSE) run --rm migrate up

migrate-down:
	$(COMPOSE) run --rm migrate down 1

tidy:
	cd server && go mod tidy
