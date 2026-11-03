.PHONY: generate lint test tidy

generate:
	cd proto && buf lint && buf generate

lint: generate
	cd proto && buf lint

test: generate
	bash scripts/test-all.sh

tidy:
	@for mod in gen/go pkg/service services/*; do \
		(cd $$mod && go mod tidy); \
	done
