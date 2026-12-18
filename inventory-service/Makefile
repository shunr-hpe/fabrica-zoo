# Copyright © 2026 OpenCHAMI a Series of LF Projects, LLC
#
# SPDX-License-Identifier: MIT

.DEFAULT_GOAL := help

GO ?= go
export GOTOOLCHAIN ?= auto

SERVICE_DIR := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
SERVICE := inventory-service
MODULE := github.com/openchami/inventory-service
GROUP := inventory-service.openchami.org
OUTPUT_sqlite := $(SERVICE_DIR)/build/$(SERVICE)
OUTPUT_postgres := $(SERVICE_DIR)/build/$(SERVICE)-postgres
OVERLAY_TARGET ?= $(SERVICE_DIR)/gen/$(SERVICE)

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
		'  generate           Generate both backends' \
		'  generate-sqlite    Generate build/inventory-service/' \
		'  generate-postgres  Generate build/inventory-service-postgres/' \
		'  apply-overlay      Apply service-owned files to gen/inventory-service/' \
		'' \
		'Fabrica is found on PATH unless FABRICA_SRC is set.' \
		'Set FABRICA to choose a different generator binary.' \
		'Set FABRICA_MODULE_REPLACE to a relative local replacement.' \
		'SQLite builds require CGO and a C compiler; Windows enables CGO.'

.PHONY: generate generate-sqlite generate-postgres apply-overlay
generate: generate-sqlite generate-postgres

apply-overlay:
	@sh '$(SERVICE_DIR)/build-parts/apply-overlay.sh' '$(abspath $(OVERLAY_TARGET))'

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
		if [ -n '$(FABRICA_MODULE_REPLACE)' ]; then \
			test -n '$(FABRICA_ROOT)' || { echo 'FABRICA_MODULE_REPLACE requires FABRICA_SRC' >&2; exit 1; }; \
			relative='$(FABRICA_MODULE_REPLACE)'; \
			case "$$$$relative" in ../*) ;; *) echo 'FABRICA_MODULE_REPLACE must start with ../' >&2; exit 1 ;; esac; \
			relative_parent=$$$${relative#../}; \
			test '$(dir $(OUTPUT_$(1)))'"$$$$relative_parent/go.mod" -ef '$(FABRICA_ROOT)/go.mod' || \
				{ echo 'FABRICA_MODULE_REPLACE does not point to FABRICA_SRC from the output directory' >&2; exit 1; }; \
		fi; \
		mkdir -p '$(SERVICE_DIR)/build'; \
		tmp=$$$$(mktemp -d '$(SERVICE_DIR)/build/.inventory-service-$(1).XXXXXX'); \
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
		sh '$(SERVICE_DIR)/build-parts/apply-overlay.sh' "$$$$tmp/$(SERVICE)"; \
		$(GO) mod tidy; \
		go_host_os=; \
		if [ '$(1)' = sqlite ]; then \
			go_host_os=$$$$($(GO) env GOHOSTOS); \
		fi; \
		if [ '$(1)' = sqlite ] && [ "$$$$go_host_os" = windows ]; then \
			CGO_ENABLED=1 $(GO) build ./...; \
		else \
			$(GO) build ./...; \
		fi; \
		if [ -n '$(FABRICA_MODULE_REPLACE)' ]; then \
			$(GO) mod edit -replace 'github.com/openchami/fabrica=$(FABRICA_MODULE_REPLACE)'; \
		fi; \
		cd '$(dir $(OUTPUT_$(1)))'; \
		mv "$$$$tmp/$(SERVICE)" '$(OUTPUT_$(1))'
endef

$(eval $(call generate_backend,sqlite))
$(eval $(call generate_backend,postgres))
