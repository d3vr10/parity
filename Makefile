.PHONY: generate lint test tidy dev-coturn

generate:
	cd proto && buf lint && buf generate

lint: generate
	cd proto && buf lint

test: generate
	bash scripts/test-all.sh

tidy:
	@for mod in gen/go pkg/service services/bff services/calls services/chat services/gateway services/identity services/matching services/moderation services/profiles; do \
		(cd $$mod && go mod tidy); \
	done

dev-coturn:
	docker compose -f deploy/compose/docker-compose.yml up -d coturn
