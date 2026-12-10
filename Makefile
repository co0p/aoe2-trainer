APPS := $(notdir $(wildcard cmd/*))
BIN := bin

.PHONY: build clean lint-xs

build:
	@mkdir -p $(BIN)
	@for app in $(APPS); do \
		go build -o "$(BIN)/$$app" "./cmd/$$app" || exit 1; \
	done

lint-xs: build
	@echo "Validating XS scripts..."
	@./bin/xs-lint resources/xs/xsdata.xs

clean:
	rm -rf $(BIN)
