all: build

##@ General

help: ## Display this help
	@awk 'BEGIN {FS = ":.*##"; printf "\nUsage:\n  make \033[36m<target>\033[0m\n"} /^[a-zA-Z_0-9-]+:.*?##/ { printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2 } /^##@/ { printf "\n\033[1m%s\033[0m\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

##@ Development

tidy: ## Clean dependencies (`go mod tidy`)
	@go mod tidy

fmt: ## Format/Lint source code (`go fmt`)
	@go fmt ./...

vet: ## Vet source code (`go vet`)
	@go vet ./...

.PHONY: test
test: tidy fmt vet ## Run Unit Tests (`go test`)
	@go test ./...
