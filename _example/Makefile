LOCAL_LDFLAGS ?= -s -w
WORKFLOW_DIR := .workflow
BUNDLE_ID := $(shell /usr/libexec/PlistBuddy -c "Print :bundleid" $(WORKFLOW_DIR)/info.plist)
CHECK_UI := $(HOME)/.gemini/config/skills/alfred-ui/scripts/check_ui.py
LOCAL_ARCHIVE := AkTest-local-arm64.alfredworkflow

.PHONY: lint
lint: ## lint Go code, info.plist, and Alfred 6 UI bundle
	go vet ./...
	plutil -lint $(WORKFLOW_DIR)/info.plist
	@if [ -f "$(CHECK_UI)" ]; then python3 "$(CHECK_UI)" "$(WORKFLOW_DIR)"; fi

.PHONY: test
test: ## run Go unit tests
	go test -v -race -cover -coverprofile coverage.txt -covermode=atomic ./...

.PHONY: build-local
build-local: ## build lean Apple Silicon (arm64) binary for personal Alfred 6 usage
	rm -f $(WORKFLOW_DIR)/exe
	CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="$(LOCAL_LDFLAGS)" -o $(WORKFLOW_DIR)/exe .

.PHONY: build
build: ## build universal binary via ak toolchain (for public releases)
	ak alfred build

.PHONY: dev
dev: build-local reload ## rebuild local arm64 binary and reload workflow in Alfred 6

.PHONY: info
info: ## show alfred workflow info
	ak alfred info

.PHONY: link
link: ## link alfred workflow
	ak alfred link

.PHONY: unlink
unlink: ## unlink alfred workflow
	ak alfred unlink

.PHONY: pack-local
pack-local: lint build-local ## lint, build arm64 binary, and pack clean .alfredworkflow archive
	@for s in $(WORKFLOW_DIR)/*.alfredui/scripts/*; do if [ -f "$$s" ]; then chmod +x "$$s"; fi; done
	rm -f $(LOCAL_ARCHIVE)
	cd $(WORKFLOW_DIR) && zip -r ../$(LOCAL_ARCHIVE) . -x '.*' '*.DS_Store' '*/__pycache__/*' '*.pyc' 'prefs.plist'

.PHONY: reload
reload: ## reload workflow in Alfred 6
	osascript -e 'tell application id "com.runningwithcrayons.Alfred" to reload workflow "$(BUNDLE_ID)"'

.PHONY: release
release: lint test ## tag and push a release (usage: make release TAG=0.2.0)
	@if [ -z "$(TAG)" ]; then \
		echo "Usage: make release TAG=0.2.0 (or TAG=v0.2.0-rc.1)"; \
		exit 1; \
	fi
	@if [ -n "$$(git status --porcelain)" ]; then \
		echo "Error: working tree is not clean. Commit or stash changes first."; \
		exit 1; \
	fi
	@tag="$(TAG)"; \
	case "$$tag" in v*) ;; *) tag="v$$tag" ;; esac; \
	if git rev-parse -q --verify "refs/tags/$$tag" >/dev/null; then \
		if [ "$$(git rev-parse "refs/tags/$$tag^{commit}")" != "$$(git rev-parse HEAD)" ]; then \
			echo "Error: tag $$tag already exists on a different commit."; \
			exit 1; \
		fi; \
		echo "Tag $$tag already points to HEAD; pushing..."; \
	else \
		git tag -a "$$tag" -m "$$tag"; \
	fi; \
	git push origin HEAD && git push origin "$$tag"

.PHONY: push
push: ## push branch, or tag & release when TAG is set (make push TAG=0.2.0)
	@if [ -n "$(TAG)" ]; then \
		$(MAKE) release TAG="$(TAG)"; \
	else \
		git push origin HEAD; \
	fi

.PHONY: help
help: ## show this help
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_0-9-]+:.*?## / {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST) | sort

.DEFAULT_GOAL := help
