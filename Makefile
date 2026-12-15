APPS := aoe2-trainer xs-lint build-order-extract
BIN := bin
DIST := dist

# Apps that ship in a release.
RELEASE_APPS := aoe2-trainer xs-lint

# Targets this host can cross-build. Windows has no cgo, so it always works.
# Darwin and Linux need cgo, so Darwin is built from macOS and Linux in CI.
HOST_OS := $(shell go env GOOS)
CROSS_TARGETS := windows/amd64
ifeq ($(HOST_OS),darwin)
CROSS_TARGETS += darwin/arm64 darwin/amd64
endif

.PHONY: build build-cross clean extract-build-orders lint-xs release test test-cross

build:
	@mkdir -p $(BIN)
	@for app in $(APPS); do \
		go build -o "$(BIN)/$$app" "./cmd/$$app" || exit 1; \
	done

# Builds the release apps for the platforms this host supports. Linux needs cgo
# and X11 headers, so CI builds it on an Ubuntu runner.
build-cross:
	@rm -rf $(DIST)
	@mkdir -p $(DIST)
	@for target in $(CROSS_TARGETS); do \
		goos=$${target%/*}; goarch=$${target#*/}; \
		cgo=1; suffix=; \
		if [ "$$goos" = "windows" ]; then cgo=0; suffix=".exe"; fi; \
		for app in $(RELEASE_APPS); do \
			echo "building $$app for $$goos/$$goarch"; \
			CGO_ENABLED=$$cgo GOOS=$$goos GOARCH=$$goarch go build -o "$(DIST)/$$app-$$goos-$$goarch$$suffix" "./cmd/$$app" || exit 1; \
		done; \
	done
	@echo "Linux is not built here; CI builds it with cgo and X11 headers."

extract-build-orders: build
	@./scripts/extract-build-orders.sh

# Runs the unit tests on this platform, which is macOS by default. Linux and
# Windows runs happen on their own CI runners.
test:
	@go test ./...

# Checks the build for the other platforms. Windows can be cross-compiled from
# any host. Linux needs X11 headers, so CI checks it on an Ubuntu runner.
test-cross:
	@echo "Checking the Windows build..."
	@GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go vet ./...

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
	rm -rf $(BIN) $(DIST)
