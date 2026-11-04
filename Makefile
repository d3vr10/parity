BACKEND := backend
FRONTEND := frontend
DEPLOY := deploy

.PHONY: generate lint test tidy dev-coturn dev-backend dev-backend-stop frontend-dev frontend-build migrate-all

generate:
	cd $(BACKEND)/proto && buf lint && buf generate

lint: generate
	cd $(BACKEND)/proto && buf lint

test: generate
	bash $(BACKEND)/scripts/test-all.sh

tidy:
	@for mod in gen/go pkg/expression pkg/service pkg/usertoken services/bff services/calls services/chat services/gateway services/identity services/matching services/moderation services/profiles; do \
		(cd $(BACKEND)/$$mod && go mod tidy); \
	done

dev-coturn:
	docker compose -f $(DEPLOY)/compose/docker-compose.yml up -d coturn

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
