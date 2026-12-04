# Pre-commit gates: `make check` runs fmt, vet, and tests with -race.
# -race is the default (not a separate step) because the registry's
# mutex is exactly the kind of code races hide in, and this repo is
# small enough that the detector costs nothing measurable.
.PHONY: fmt vet test test-race check

fmt: ## Fail loudly if gofmt lists files
	@test -z "$$(gofmt -l .)" || (echo "unformatted files:" && gofmt -l . && exit 1)

vet: ## Vet all packages
	go vet ./...

test: ## Run all tests
	go test ./...

test-race: ## Run all tests with the race detector
	go test -race ./...

check: fmt vet test-race ## Pre-commit gates (fmt, vet, test -race)
