# Copyright © 2026 OpenCHAMI a Series of LF Projects, LLC
#
# SPDX-License-Identifier: MIT

.DEFAULT_GOAL := help

GO ?= go
export GOTOOLCHAIN ?= auto

SERVICE_DIR := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
SERVICE := example-annotations
MODULE := github.com/openchami/example-annotations
GROUP := example-annotations.openchami.org
OUTPUT_sqlite := $(SERVICE_DIR)/build/$(SERVICE)-sqlite
OUTPUT_postgres := $(SERVICE_DIR)/build/$(SERVICE)-postgres

ifneq ($(origin FABRICA_SRC),undefined)
ifeq ($(strip $(FABRICA_SRC)),)
$(error FABRICA_SRC is set but empty)
endif
FABRICA_ROOT := $(abspath $(FABRICA_SRC))
FABRICA := $(FABRICA_ROOT)/bin/fabrica
else
FABRICA := fabrica
endif

# Native Windows Go and Fabrica binaries need native paths under Cygwin.
hostpath = $(shell cygpath -m '$(1)' 2>/dev/null || printf '%s' '$(1)')

.PHONY: help
help:
	@printf '%s\n' \
		'Usage: make <target> [FABRICA_SRC=/path/to/fabrica]' \
		'' \
		'Targets:' \
		'  help               Show this usage' \
		'  build              Generate, check annotations, and build both backends' \
		'  generate           Generate and build both backends under build/' \
		'  generate-sqlite    Build build/example-annotations-sqlite/' \
		'  generate-postgres  Build build/example-annotations-postgres/' \
		'  test               Recheck annotations in both generated services' \
		'  clean              Remove build/' \
		'' \
		'Fabrica is found on PATH unless FABRICA_SRC is set.' \
		'Generation refuses to overwrite an existing output directory.'

.PHONY: build generate generate-sqlite generate-postgres test clean
build: generate
generate: generate-sqlite generate-postgres

define generate_backend
generate-$(1):
	@set -eu; \
		if [ -n '$(FABRICA_ROOT)' ]; then \
			test -f '$(FABRICA)' && test -x '$(FABRICA)' || { echo 'Fabrica executable not found: $(FABRICA)' >&2; exit 1; }; \
			test -f '$(FABRICA_ROOT)/go.mod' || { echo 'Fabrica go.mod not found: $(FABRICA_ROOT)/go.mod' >&2; exit 1; }; \
		else \
			command -v '$(FABRICA)' >/dev/null || { echo 'Fabrica executable not found on PATH' >&2; exit 1; }; \
		fi; \
		if [ -e '$(OUTPUT_$(1))' ] || [ -L '$(OUTPUT_$(1))' ]; then \
			echo 'Output already exists: $(OUTPUT_$(1))' >&2; exit 1; \
		fi; \
		mkdir -p '$(SERVICE_DIR)/build'; \
		tmp=$$$$(mktemp -d '$(SERVICE_DIR)/build/.example-annotations-$(1).XXXXXX'); \
		trap 'rm -rf "$$$$tmp"' EXIT HUP INT TERM; \
		'$(FABRICA)' init '$(SERVICE)' --module '$(MODULE)' --group '$(GROUP)' \
			--storage-version v1 --storage-type ent --db '$(1)' \
			--dir "$$$$(cygpath -m "$$$$tmp" 2>/dev/null || printf '%s' "$$$$tmp")"; \
		cd "$$$$tmp/$(SERVICE)"; \
		if [ -n '$(FABRICA_ROOT)' ]; then \
			go_version=$$$$(awk '/^go / {print $$$$2; exit}' '$(FABRICA_ROOT)/go.mod'); \
			test -n "$$$$go_version" || { echo 'No Go version in $(FABRICA_ROOT)/go.mod' >&2; exit 1; }; \
			$(GO) mod edit -replace 'github.com/openchami/fabrica=$(call hostpath,$(FABRICA_ROOT))' -go "$$$$go_version"; \
		fi; \
		'$(FABRICA)' add resources '$(call hostpath,$(SERVICE_DIR)/structs)'; \
		'$(FABRICA)' generate; \
		cp '$(SERVICE_DIR)/tests/annotations_test.go' internal/storage/ent/schema/annotations_test.go; \
		$(GO) mod tidy; \
		$(GO) test ./internal/storage/ent/schema -count=1; \
		$(GO) build ./...; \
		$(GO) build -o bin/server ./cmd/server; \
		cd '$(SERVICE_DIR)'; \
		mv "$$$$tmp/$(SERVICE)" '$(OUTPUT_$(1))'
endef

$(eval $(call generate_backend,sqlite))
$(eval $(call generate_backend,postgres))

test:
	@set -eu; \
		for backend in sqlite postgres; do \
			output='$(SERVICE_DIR)/build/$(SERVICE)-'$$backend; \
			test -d "$$output" || { echo "Generate the $$backend service first" >&2; exit 1; }; \
			cp '$(SERVICE_DIR)/tests/annotations_test.go' "$$output/internal/storage/ent/schema/annotations_test.go"; \
			(cd "$$output" && $(GO) test ./internal/storage/ent/schema -count=1); \
		done

clean:
	rm -rf -- '$(SERVICE_DIR)/build'
