BACKEND := backend
FRONTEND := frontend

.PHONY: generate lint test tidy dev-coturn frontend-dev frontend-build

generate:
	cd $(BACKEND)/proto && buf lint && buf generate

lint: generate
	cd $(BACKEND)/proto && buf lint

test: generate
	bash $(BACKEND)/scripts/test-all.sh

tidy:
	@for mod in gen/go pkg/service pkg/usertoken services/bff services/calls services/chat services/gateway services/identity services/matching services/moderation services/profiles; do \
		(cd $(BACKEND)/$$mod && go mod tidy); \
	done

dev-coturn:
	docker compose -f $(BACKEND)/deploy/compose/docker-compose.yml up -d coturn

frontend-dev:
	cd $(FRONTEND) && npm run dev

frontend-build:
	cd $(FRONTEND) && npm run build
