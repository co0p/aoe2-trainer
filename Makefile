APPS := $(notdir $(wildcard cmd/*))
BIN := bin

.PHONY: build clean

build:
	@mkdir -p $(BIN)
	@for app in $(APPS); do \
		go build -o "$(BIN)/$$app" "./cmd/$$app" || exit 1; \
	done

clean:
	rm -rf $(BIN)
