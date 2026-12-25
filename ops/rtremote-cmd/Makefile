APP_NAME := rtremote-cmd
DIST_DIR := .dist
VERSION  := v0.2.0
COMMIT   := $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD    := $(shell date +%Y%m%d%H%M%S%3N)
LDFLAGS  := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.build=$(BUILD)

.PHONY: all linux windows clean

all: linux windows

linux:
	@mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)-linux-amd64 ./cmd/rtremote-cmd

windows:
	@mkdir -p $(DIST_DIR)
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="$(LDFLAGS)" -o $(DIST_DIR)/$(APP_NAME)-windows-amd64.exe ./cmd/rtremote-cmd 

clean:
	rm -rf $(DIST_DIR)