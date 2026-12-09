.PHONY: help build install validate update clean bump-version

BINARY_NAME := archutil
GO := go
GOFLAGS := -v
VERSION ?= $(shell cat .version 2>/dev/null || echo "latest")
BUILD_DIR := ./bin
VALIDATION_SCRIPT := ./scripts/validate.sh
CLEANUP_SCRIPT := ./scripts/cleanup.sh

help:
	clear;
	@echo "Makefile usage help:"
	@echo "  make help          - Display this message"
	@echo "  make build         - Build the binary"
	@echo "  make install       - Install to GOBIN or GOPATH/bin"
	@echo "  make validate      - Run some checks"
	@echo "  make update        - Update module dependencies"
	@echo "  make clean         - Remove build artifacts"
	@echo "  make bump-version  - Automatic versioning, creates a new version"
	
build:
	@echo ":: Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	$(GO) build $(GOFLAGS) -ldflags="-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd/$(BINARY_NAME)

install:
	@echo ":: Installing $(BINARY_NAME)..."
	$(GO) install $(GOFLAGS) -ldflags="-X main.version=$(VERSION)" ./cmd/$(BINARY_NAME)

validate:
	@bash -c $(VALIDATION_SCRIPT)

update:
	@echo ":: Updating module dependencies..."
	$(GO) get -u ./...
	$(GO) mod tidy

clean:
	@echo ":: Cleaning build artifacts..."
	@bash -c $(CLEANUP_SCRIPT)

bump-version:
	@read -p "Enter new version (current: $(shell cat .version 2>/dev/null || echo latest)): " NEW_VERSION; \
	VERSION_CLEAN=$$(echo "$$NEW_VERSION" | sed 's/^v//'); \
	FULL_TAG="v$$VERSION_CLEAN"; \
	echo "$$VERSION_CLEAN" > .version; \
	git add .version; \
	git commit -S -m "chore: bump version to $$FULL_TAG"; \
	echo ":: Version bumped to $$FULL_TAG"; \
	echo ":: Don't forget to: git push && git tag $$FULL_TAG && git push --tags"
