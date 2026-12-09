LOCAL_LDFLAGS ?= -s -w
WORKFLOW_DIR := .workflow
BUNDLE_ID := $(shell /usr/libexec/PlistBuddy -c "Print :bundleid" $(WORKFLOW_DIR)/info.plist)
CHECK_UI := $(HOME)/.gemini/config/skills/alfred-ui/scripts/check_ui.py
GIT_SHA := $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)
HAS_GO := $(wildcard go.mod)
HAS_PY_TESTS := $(wildcard tests)
ifneq ($(HAS_GO),)
LOCAL_ARCHIVE := AkTest-local-arm64-$(GIT_SHA).alfredworkflow
else
LOCAL_ARCHIVE := AkTest-local-$(GIT_SHA).alfredworkflow
endif

.PHONY: lint
lint: ## lint Go code (if present), scripts, info.plist, and Alfred 6 UI bundle
ifneq ($(HAS_GO),)
	go vet ./...
endif
	@for s in $(WORKFLOW_DIR)/scripts/*.sh; do if [ -f "$$s" ]; then sh -n "$$s"; fi; done
	plutil -lint $(WORKFLOW_DIR)/info.plist
	@if [ -f "$(CHECK_UI)" ] && ls -d $(WORKFLOW_DIR)/*.alfredui >/dev/null 2>&1; then python3 "$(CHECK_UI)" "$(WORKFLOW_DIR)"; fi

.PHONY: test
test: ## run unit tests (Go and/or Python, if present)
ifneq ($(HAS_GO),)
	go test -v -race -cover -coverprofile coverage.txt -covermode=atomic ./...
endif
ifneq ($(HAS_PY_TESTS),)
	python3 -m unittest discover -s tests -v
endif
ifeq ($(HAS_GO)$(HAS_PY_TESTS),)
	@echo "No Go module or Python tests found; skipping tests."
endif

.PHONY: build-local
build-local: ## build lean Apple Silicon (arm64) binary for personal Alfred 6 usage (stamped with git short SHA)
ifneq ($(HAS_GO),)
	rm -f $(WORKFLOW_DIR)/exe
	CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="$(LOCAL_LDFLAGS) -X main.commit=$(GIT_SHA)" -o $(WORKFLOW_DIR)/exe .
	@echo "Built $(WORKFLOW_DIR)/exe ($(GIT_SHA))"
else
	@echo "No Go module; skipping build-local."
endif

.PHONY: build
build: ## build universal binary via ak toolchain (for public releases, if Go module present)
ifneq ($(HAS_GO),)
	ak alfred build
else
	@echo "No Go module; skipping build."
endif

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
