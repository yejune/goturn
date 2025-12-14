BINARY_NAME=goturn
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_DIR=build

.PHONY: all build install clean

all: build

build:
	@mkdir -p $(BUILD_DIR)
	go build -ldflags="-X 'github.com/yejune/goturn/cmd.Version=$(VERSION)'" -o $(BUILD_DIR)/$(BINARY_NAME) .

install: build
	@echo "Installing $(BINARY_NAME) to /usr/local/bin..."
	@sudo cp $(BUILD_DIR)/$(BINARY_NAME) /usr/local/bin/$(BINARY_NAME)
	@echo "Done! Run 'goturn' to start."

clean:
	rm -rf $(BUILD_DIR)

# Build for multiple platforms
release:
	@mkdir -p $(BUILD_DIR)
	GOOS=darwin GOARCH=arm64 go build -ldflags="-X 'github.com/yejune/goturn/cmd.Version=$(VERSION)'" -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-arm64 .
	GOOS=darwin GOARCH=amd64 go build -ldflags="-X 'github.com/yejune/goturn/cmd.Version=$(VERSION)'" -o $(BUILD_DIR)/$(BINARY_NAME)-darwin-amd64 .
	GOOS=linux GOARCH=amd64 go build -ldflags="-X 'github.com/yejune/goturn/cmd.Version=$(VERSION)'" -o $(BUILD_DIR)/$(BINARY_NAME)-linux-amd64 .
