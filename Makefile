# =============================================================================
# checksum — Makefile (build-system interface, R07)
#
# This is the standard, language-agnostic build-system interface that CI binds
# to (R07). CI calls `make <target>` instead of raw language-specific commands,
# so these targets stay identical across CI providers (GitHub / GitLab / Forgejo).
#
# Parameterized by APP_CLASS (R07 / class-server.md, Q-category):
#   APP_CLASS=cli   binary via goreleaser (B01/B02); image optional (B03)
#
# Single-application repository -> `make + tools` (R10).
#
# Interface targets:
#   make build       goreleaser build --snapshot --clean -> dist/ (B01/B02)
#   make test        go test ./...  (current real behavior — NO -race, NO
#                                    coverage gate; those are a separate effort)
#   make lint        go vet ./... + gofmt check (currently-runnable checks only;
#                    golangci-lint/gosec/govulncheck/go-arch-lint are a separate
#                    effort and are NOT invoked here)
#   make mutation    gremlins gate — DECLARED but NOT yet configured (separate
#                    effort); fails with a clear message when gremlins is absent
#   make fmt         gofmt -w . (fix formatting)
#   make clean       rm -rf dist/
#
# NOT declared (N31 — a CI job MUST NOT call a target that is not declared):
#   - `container-image`: CLI class and no Dockerfile exists (image optional,
#     B03; none is built here).
#   - `e2e`: no e2e tests / no harness exist.
#
# gitleaks (secret scan, C03) stays OUTSIDE this interface — it would be a
# dedicated CI hard-gate job (R07/N31) and is not yet configured.
# =============================================================================

# App class: cli | server | lib | batch (drives artefacts & optional targets).
APP_CLASS ?= cli

# Binary name.
APP ?= checksum

.PHONY: build test lint mutation fmt clean

## Build binaries for ALL intended architectures into dist/ (single artifact).
## Uses goreleaser so the same artifact feeds the binary release (B01/B02).
## Matches the current CI build job (`goreleaser build --snapshot --clean`).
build:
	goreleaser build --snapshot --clean

## Unit tests. Current real behavior: `go test ./...` (no -race, no coverage
## gate — the race detector and the >=85% coverage gate are a SEPARATE, later
## effort and are intentionally NOT added here, to keep CI green as-is).
test:
	go test ./...

## Language linters — currently-runnable checks only: `go vet` + a gofmt check.
## golangci-lint / gosec / govulncheck / go-arch-lint are NOT installed and NOT
## invoked (wiring them in is a separate quality-gate effort). gitleaks stays a
## dedicated CI job, outside this interface (R07/N31).
lint:
	@echo ">> language linters (Go): go vet + gofmt"
	go vet ./...
	@out=$$(gofmt -l .); \
	if [ -n "$$out" ]; then \
		echo "ERROR: the following files are not gofmt-formatted:" >&2; \
		echo "$$out" >&2; \
		exit 1; \
	fi; \
	echo ">> gofmt: clean"

## Mutation testing gate via gremlins (C08GO). DECLARED as the interface target
## (R07) but NOT yet configured: gremlins is not installed and the gate is a
## separate, later effort. This target is intentionally NOT bound in CI. It
## fails with a clear message if gremlins is absent, and runs the real gate if
## it is present — it never falsely reports compliance.
mutation:
	@if ! command -v gremlins >/dev/null 2>&1; then \
		echo "ERROR: 'gremlins' is not installed." >&2; \
		echo "The mutation gate (C08GO) is a separate, later effort and is not" >&2; \
		echo "configured in this repo; it is intentionally not wired into CI." >&2; \
		exit 1; \
	fi
	gremlins unleash ./... --threshold-efficacy=80 --threshold-mcover=80

## Fix formatting (gofmt write).
fmt:
	gofmt -w .

## Clean build artifacts.
clean:
	rm -rf dist/
