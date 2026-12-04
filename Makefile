COVER ?= coverage.out
ENTRYPOINT ?= ./...
BUILD_DIR ?= ./bin
BINARY ?= goxmlview

GREEN  := \033[32m
CYAN   := \033[36m
YELLOW := \033[33m
BOLD   := \033[1m
RESET  := \033[0m

.DEFAULT_GOAL := help

.PHONY: help build test test-race cover cover-html vet fmt check deps tidy docs clean

##@ ⚙️ General
help: ## Show this help
	@awk 'BEGIN {print "📚 $(BOLD)goxmlview$(RESET) — available targets"; FS = ":.*## "} \
		/^##@/ {printf "\n$(BOLD)%s$(RESET)\n", substr($$0, 5)} \
		/^[a-zA-Z_-]+:.*## / {printf "  $(CYAN)%-18s$(RESET) %s\n", $$1, $$2} \
		END {print ""}' $(MAKEFILE_LIST)

##@ 📦 Build
build: check ## 🔨 Compile (ENTRYPOINT=./...) + link mains to BUILD_DIR/ (BINARY for single main)
	@echo ""
	@echo "$(CYAN)🔨 Building $(ENTRYPOINT)…$(RESET)"
	@mkdir -p $(BUILD_DIR)
	@mains=$$(go list -f '{{if eq .Name "main"}}{{.ImportPath}}{{end}}' $(ENTRYPOINT) 2>/dev/null); \
	if [ -z "$$mains" ]; then \
		go build $(ENTRYPOINT); \
		echo "$(GREEN)✅ Build ok (library, no main to link)$(RESET)"; \
	elif [ "$$(echo $$mains | wc -w)" -eq 1 ]; then \
		go build -trimpath -o $(BUILD_DIR)/$(BINARY) $$mains; \
		echo "$(GREEN)✅ Build ok → $(BUILD_DIR)/$(BINARY)$(RESET)"; \
	else \
		for m in $$mains; do \
			name=$$(basename $$m); \
			go build -trimpath -o $(BUILD_DIR)/$$name $$m; \
			echo "$(GREEN)✅ Built → $(BUILD_DIR)/$$name ($$m)$(RESET)"; \
		done; \
	fi

test: ## 🧪 Run all tests
	@echo ""
	@echo "$(CYAN)🧪 Testing…$(RESET)"
	@go test ./...
	@echo "$(GREEN)✅ Tests ok$(RESET)"

test-race: ## 🏁 Run all tests with the race detector
	@echo ""
	@echo "$(CYAN)🏁 Testing with -race…$(RESET)"
	@go test -race ./...
	@echo "$(GREEN)✅ Race tests ok$(RESET)"

vet: ## 🔍 Vet all packages
	@echo ""
	@echo "$(CYAN)🔍 Vetting…$(RESET)"
	@go vet ./...
	@echo "$(GREEN)✅ Vet ok$(RESET)"

fmt: ## ✨ Check formatting (fails loudly if files listed)
	@echo ""
	@echo "$(CYAN)✨ Checking format…$(RESET)"
	@out=$$(gofmt -l .); if [ -z "$$out" ]; then echo "$(GREEN)✅ Format clean$(RESET)"; else echo "$$out"; echo "$(YELLOW)⚠️ Unformatted files above$(RESET)"; exit 1; fi

check: fmt vet test ## ✅ Run all pre-check gates (fmt, vet, test)
	@echo ""
	@echo "$(GREEN)✅ All gates green$(RESET)"

##@ 📥 Dependencies
deps: ## ⬇️ Download module dependencies
	@echo ""
	@echo "$(CYAN)⬇️ Downloading dependencies…$(RESET)"
	@go mod download
	@echo "$(GREEN)✅ Dependencies ok$(RESET)"

tidy: ## 🧹 Tidy go.mod/go.sum
	@echo ""
	@echo "$(CYAN)🧹 Tidying modules…$(RESET)"
	@go mod tidy
	@echo "$(GREEN)✅ Tidy ok$(RESET)"

##@ 📊 Coverage
cover: ## 📊 Run tests with coverage (COVER=coverage.out)
	@echo ""
	@echo "$(CYAN)📊 Covering…$(RESET)"
	@go test -coverprofile=$(COVER) ./...
	@go tool cover -func=$(COVER)
	@echo "$(GREEN)✅ Cover ok ($(COVER))$(RESET)"

cover-html: cover ## 🌐 Open coverage as HTML (COVER=coverage.html)
	@echo ""
	@echo "$(CYAN)🌐 Generating HTML report…$(RESET)"
	@go tool cover -html=$(COVER) -o coverage.html
	@echo "$(GREEN)✅ Report written to coverage.html$(RESET)"

##@ 📖 Docs
docs: ## 📖 Show package documentation
	@echo ""
	@for p in $$(go list ./...); do echo "$(CYAN)$$p$(RESET)"; go doc $$p; echo ""; done

clean: ## 🗑️ Remove generated files (coverage reports + BUILD_DIR/)
	@echo ""
	@rm -f $(COVER) coverage.html
	@rm -rf $(BUILD_DIR)
	@echo "$(GREEN)✅ Cleaning…$(RESET)"
