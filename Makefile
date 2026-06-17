.PHONY: all build install test clean help

BINARY := deck
INSTALL_DIR := /usr/local/bin

all: build

build:
	@echo "Building deck..."
	go build -o $(BINARY) .

install: build
	@echo "Installing deck to $(INSTALL_DIR)..."
	install -m 755 $(BINARY) $(INSTALL_DIR)/$(BINARY)
	@echo "Installed deck to $(INSTALL_DIR)/$(BINARY)"

test:
	@echo "Running tests..."
	go test -v -count=1 ./...

clean:
	@echo "Cleaning..."
	rm -f $(BINARY)
	@echo "Clean complete."

help:
	@echo "deck Makefile"
	@echo ""
	@echo "Targets:"
	@echo "  all       Default: build"
	@echo "  build     Build the deck binary"
	@echo "  install   Install deck to $(INSTALL_DIR)"
	@echo "  test      Run test suite"
	@echo "  clean     Remove build artifacts"
	@echo "  help      Show this message"
