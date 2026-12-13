APPS := aoe2-trainer xs-lint build-order-extract
BIN := bin

.PHONY: build clean extract-build-orders lint-xs release

build:
	@mkdir -p $(BIN)
	@for app in $(APPS); do \
		go build -o "$(BIN)/$$app" "./cmd/$$app" || exit 1; \
	done

extract-build-orders: build
	@./scripts/extract-build-orders.sh

lint-xs: build
	@echo "Validating XS scripts..."
	@./bin/xs-lint resources/xs/xsdata.xs

release:
	@if [ -z "$(VERSION)" ]; then \
		echo "Usage: make release VERSION=0.1.0"; \
		exit 1; \
	fi
	@if ! git diff-index --quiet HEAD --; then \
		echo "Error: working directory has uncommitted changes"; \
		exit 1; \
	fi
	@echo "Creating release v$(VERSION)..."
	git tag -a v$(VERSION) -m "Release v$(VERSION)"
	git push origin v$(VERSION)
	@echo "Release pushed. GitHub Actions will build and publish binaries."

clean:
	rm -rf $(BIN)
