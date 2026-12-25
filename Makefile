golangci_version=v1.64.8
golangci_installed_version=$(shell golangci-lint version --format short 2>/dev/null)

lint-install:
ifneq ($(golangci_installed_version),$(golangci_version))
	@echo "--> Installing golangci-lint $(golangci_version)"
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@$(golangci_version)
endif

lint:
	@echo "--> Running linter"
	$(MAKE) lint-install
	@./scripts/lint-all.sh

lint-fix:
	@echo "--> Running linter"
	$(MAKE) lint-install
	@./scripts/lint-all.sh --fix


test:
	@echo "--> Running tests"
	@go test -race ./... -v

# Runs every endpoint against the live API. Needs a Demo API key, see .env.example.
# Use `make test-integration ARGS=-strict-fields` to fail on response fields missing from our types.
test-integration:
	@echo "--> Running integration tests"
	@go test -tags=integration -count=1 -timeout=10m -v ./integration $(ARGS)
