# AGENTS.md — Operating Guide for AI Agents

This file gives an agent (human or AI) everything needed to work on the
`checksum` repository safely. It describes the project **as it is today**,
including its known defects. Read it before making changes.

---

## Repo overview

`checksum` is a **hand-written Go CLI** that records and verifies file
**length, SHA-1 and SHA-256** digests in a JSON "database" file, and indexes new
files from a data directory.

* **Module / repo:** `github.com/teran/checksum`
* **Default branch:** `master`
* **Class:** CLI (Q02) — a short-lived binary, distributed via **goreleaser**.
  No container image, no network listener, no outbound HTTP.
* **License:** GPL-2.0.

### Layout

```text
main.go                  entrypoint / composition root (open DB, compile pattern,
                         errgroup verify pass, new-file scan, Commit, summary)
config.go                newConfig(): typed config struct + defaults (cosiner/flag)
operations.go            flength, generateActualChecksum, verify, completeArgs,
                         isApplicable, printVersion
database/legacy/         JSON DB (Schema/DataObject); mutex-guarded CRUD + Commit
utils/concurrent/        concurrent multi-writer over io.Writers (SHA1+SHA256)
.github/workflows/       verify.yml + release.yml (GitHub Actions)
contrib/complete.d/      bash/zsh completion script
```

---

## How to build

The build-system interface (R07) is a **Makefile** at the repo root
(parameterized by `APP_CLASS=cli`). CI binds to it:

* `make build` — `goreleaser build --snapshot --clean` → `dist/`.
* `make lint` — `go vet ./...` + a `gofmt` check.
* `make test` — `go test ./...`.
* `make mutation` — declared for interface completeness but **not** wired into
  CI (gremlins not installed; the gate is a separate effort).
* `make fmt`, `make clean` — convenience.

Build a local (snapshot) binary directly with goreleaser:

```bash
goreleaser build --snapshot --clean
```

The binary is `checksum`. It embeds `appVersion` / `buildTimestamp` via ldflags
defined in `.goreleaser.yaml`.

To build without goreleaser (plain Go):

```bash
go build -o checksum .
```

---

## How to test

```bash
go test ./...
```

That is the exact command `make test` (and CI) runs. Note:

* Tests exist for all modules: `database/legacy/database_test.go` +
  `database_extra_test.go`, `utils/concurrent/writer_test.go` +
  `writer_error_test.go`, and root `main_test.go`, `config_test.go`,
  `operations_test.go`.
* Aggregate coverage is ~86%, which reaches the hand-written C09 threshold
  (≥ 85%), but CI runs only `make test` (`go test ./...` without `-cover`), so
  **no coverage gate is enforced**.
* CI runs `go test`, **not** `go test -race`. The concurrency path is now
  guarded by race tests in the database suite that pass under
  `go test -race ./...`, but the detector is still not part of CI.

---

## Git workflow

* Branch from **`master`**; open a pull request back to **`master`**.
* Default branch is `master` (never `main`).
* The orchestrator/release process handles commits and tagging; when working as
  a sub-agent, do not push or tag unless explicitly asked.

---

## Known constraints & defects (read before editing)

These are **current-state facts** documented honestly in `SPEC.md`. Fix them if
your task touches the relevant code; otherwise do not assume they are handled.

1. **Stale / inconsistent Go version (C05/N33).** `go.mod` declares
   `go 1.26.0`; CI pins `1.25.x` (which is **below** go.mod). Both are behind
   the appspec SSOT (Go 1.27.5). If you bump Go, update **both** `go.mod` and
   the CI `setup-go` versions together.

2. **No CI quality gates yet.** A Makefile build-system interface (R07) is
   present, and CI runs markdownlint + `make lint` (`go vet` + gofmt) + `make
   test` (`go test ./...`) + goreleaser build/release. **Absent:**
   coverage gate, `-race`, golangci-lint, gosec, govulncheck, gitleaks, gremlins
   (mutation), go-arch-lint, e2e. Do **not** write docs or badges implying these
   exist.

3. **Deprecated dependencies (S13).** `github.com/pkg/errors`,
   `gopkg.in/cheggaaa/pb.v1`, and stdlib `io/ioutil` are deprecated. Migrate
   only if your task is dependency cleanup.

4. **Flat, non-layered layout (A01/A03).** `package main` + `database/legacy` +
   `utils/concurrent`. No `cmd/`/`domain/`/`application`/`infrastructure`
   layering, no `internal/`, no arch-gate.

5. **Security defects (remaining).** Symlinks are followed with no
   canonicalization/O_NOFOLLOW (symlink-escape + TOCTOU); filenames are printed
   raw to stdout (ANSI injection). No HITL/backup for `--delete-missed`. (The
   former 0644 permissions defect is fixed — the DB is now written 0600.)

---

## Coding conventions observed

* **Language / style:** Go. Follow `gofmt` formatting. There is no enforced
  linter in CI yet, but keep code idiomatic.
* **Config:** parsed centrally in `newConfig()` (`config.go`) via `cosiner/flag`
  into a **typed struct** with `names`/`usage` tags. Add new flags there, not in
  business logic. `newConfig()` is covered by isolated unit tests
  (`config_test.go`: `TestNewConfigDefaults` and others).
* **Logging / output:** stdlib `log` for fatal errors + `fmt.Printf` for
  user-facing status lines, colored with `fatih/color`. Do **not** introduce
  logrus without a deliberate decision (the project currently uses stdlib).
* **Output tags:** `[INFO]`, `[OK]`, `[FAIL]`, `[MISS]`, `[CALCULATED]`,
  `[WARN]`/`[NOTE]`, plus a final summary block. Preserve these in user-facing
  output.
* **Concurrency:** `golang.org/x/sync/errgroup` with `SetLimit`; counters use
  `sync/atomic`. `MapObjects()` returns a **deep copy** built under the
  per-instance mutex, so it is safe to mutate the returned map/objects.
* **Tests:** `stretchr/testify` `suite`/`require`. Add tests for any code you
  change, following the existing suite style.

---

## Planned but not yet implemented

* The target **CI quality gates** (coverage ≥ 85% hand-written, `-race`,
  golangci-lint, gosec, govulncheck, gitleaks, gremlins, go-arch-lint, e2e).
  The Makefile build-system interface (R07) is present; these gates are a
  **separate, later effort** — they are intentionally **not** present today, and
  documentation must not claim they are.

---

## Sub-agent note

If you need architectural clarification beyond what is documented here, flag it
in your report for the orchestrator to dispatch an architectural briefing —
do **not** spawn sub-agents yourself.
