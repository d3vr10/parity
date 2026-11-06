BACKEND := backend
FRONTEND := frontend
DEPLOY := deploy
COMPOSE_DIR := $(DEPLOY)/compose
COMPOSE := docker compose --project-directory $(COMPOSE_DIR) -f docker-compose.yml

.PHONY: generate lint test tidy dev-coturn dev-infra dev-backend dev-backend-stop frontend-dev frontend-build migrate-all

generate:
	cd $(BACKEND)/proto && buf lint && buf generate

lint: generate
	cd $(BACKEND)/proto && buf lint

test: generate
	bash $(BACKEND)/scripts/test-all.sh

tidy:
	@for mod in gen/go pkg/expression pkg/service pkg/usertoken services/bff services/calls services/chat services/gateway services/identity services/matching services/moderation services/presence services/profiles; do \
		(cd $(BACKEND)/$$mod && go mod tidy); \
	done

dev-coturn:
	docker compose -f $(COMPOSE_DIR)/docker-compose.yml up -d coturn

dev-infra:
	@bash $(COMPOSE_DIR)/ensure-env.sh
	$(COMPOSE) up -d postgres valkey

dev-backend:
	bash $(BACKEND)/scripts/dev-services.sh start

dev-backend-stop:
	bash $(BACKEND)/scripts/dev-services.sh stop

frontend-dev:
	cd $(FRONTEND) && npm run dev

frontend-build:
	cd $(FRONTEND) && npm run build

migrate-all:
	bash $(BACKEND)/scripts/migrate-all.sh
