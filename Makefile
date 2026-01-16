FOLDER_BUILD=./build
PATH_MAIN_FILE=./cmd/api/main.go
PATH_WIRE_MAIN_FILE=./internal/server

CGO_ENABLED ?= 1
GOOS ?= linux
GOARCH ?= amd64

clean:
	@echo "CLEANING OLD BUILD..."
	@mkdir -p $(FOLDER_BUILD)
	@rm -rf $(FOLDER_BUILD)/*

wire:
	@rm -rf $(PATH_WIRE_MAIN_FILE)/wire_gen.go
	@cd $(PATH_WIRE_MAIN_FILE) && wire

build: clean wire
	@echo "BUILDING BINARY GOLANG APP..."
	@CGO_ENABLED=$(CGO_ENABLED) GOOS=$(GOOS) GOARCH=$(GOARCH) go build -o $(FOLDER_BUILD)/main $(PATH_MAIN_FILE)

run: build
	@echo "RUNNING GO APP..."
	@$(FOLDER_BUILD)/main
	