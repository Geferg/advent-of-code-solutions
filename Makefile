AOC_VERSION := v0.1.0
AOC_MODULE := github.com/geferg/advent-of-code-environment/cmd/aoc
ENV_DIR ?= ../advent-of-code-environment
.PHONY: setup setup-local
# Requires the environment module and version to be published.
setup:
	mkdir -p "$(HOME)/.local/bin"
	GOBIN="$(HOME)/.local/bin" go install $(AOC_MODULE)@$(AOC_VERSION)

# For local development before publication (or when testing untagged changes).
setup-local:
	$(MAKE) -C "$(ENV_DIR)" install
