BINARY  := uuid
DIST    := dist
LDFLAGS := -s -w

# Release targets, matching .github/workflows/release.yml
PLATFORMS := darwin/amd64 darwin/arm64 linux/amd64 linux/arm64 windows/amd64

.DEFAULT_GOAL := build

.PHONY: help all build test vet fmt check tidy update dist clean

help: ## Show this help
	@grep -E '^[a-z]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-8s %s\n", $$1, $$2}'

all: check build ## Format check, vet, test, then build

build: ## Build ./uuid for this machine
	go build -o $(BINARY) .

test: ## Run all tests
	go test ./...

vet: ## Run go vet
	go vet ./...

fmt: ## Format code with go fmt
	go fmt ./...

check: ## Fail if code is unformatted, then vet and test
	@unformatted=$$(gofmt -l $$(find . -name '*.go' -not -path './vendor/*')); \
	if [ -n "$$unformatted" ]; then echo "Needs gofmt:"; echo "$$unformatted"; exit 1; fi
	go vet ./...
	go test ./...

tidy: ## Tidy go.mod and re-sync vendor/
	go mod tidy
	go mod vendor

update: ## Update all dependencies, then tidy and re-vendor
	go get -u ./...
	go mod tidy
	go mod vendor

dist: ## Cross-compile release binaries into dist/ (like the release workflow)
	@mkdir -p $(DIST)
	@for p in $(PLATFORMS); do \
		os=$${p%/*}; arch=$${p#*/}; ext=; \
		[ "$$os" = windows ] && ext=.exe; \
		out=$(DIST)/$(BINARY)-$$os-$$arch$$ext; \
		echo "building $$out"; \
		GOOS=$$os GOARCH=$$arch go build -mod=vendor -ldflags="$(LDFLAGS)" -o $$out . || exit 1; \
	done

clean: ## Remove ./uuid and dist/
	rm -f $(BINARY)
	rm -rf $(DIST)
