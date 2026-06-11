BINARY      := linguistics-mcp
WORDNET_URL := https://wordnetcode.princeton.edu/wn3.1.dict.tar.gz
DATA_DIR    := data/wordnet
TARBALL     := /tmp/wn3.1.dict.tar.gz

.PHONY: all build data run run-data tidy fmt vet lint check test clean

all: build

build:
	go build -o $(BINARY) .

# Download and extract WordNet 3.1 dict files from Princeton University.
# Requires curl or wget, and tar.
data: $(DATA_DIR)/data.noun

$(DATA_DIR)/data.noun:
	@mkdir -p $(DATA_DIR)
	@echo "Downloading WordNet 3.1 dict files from Princeton University…"
	@if command -v curl >/dev/null 2>&1; then \
		curl -L -o $(TARBALL) $(WORDNET_URL); \
	elif command -v wget >/dev/null 2>&1; then \
		wget -O $(TARBALL) $(WORDNET_URL); \
	else \
		echo "ERROR: neither curl nor wget found"; exit 1; \
	fi
	@echo "Extracting…"
	@tar -xzf $(TARBALL) -C $(DATA_DIR) --strip-components=1
	@rm -f $(TARBALL)
	@echo "WordNet data ready in $(DATA_DIR)/"
	@ls -lh $(DATA_DIR)/data.*

tidy:
	go mod tidy

fmt:
	go fmt ./...

vet:
	go vet ./...

lint: fmt vet

check: lint test

test:
	go test ./...

run: build
	./$(BINARY)

run-data: data build run

clean:
	rm -f $(BINARY)

clean-data:
	rm -rf $(DATA_DIR)
