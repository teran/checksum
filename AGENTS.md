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

Build a local (snapshot) binary with goreleaser:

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

That is the exact command CI runs. Note:

* The only tests are `database/legacy/database_test.go` and
  `utils/concurrent/writer_test.go`, both **happy-path**.
* There are **no tests** for `main.go`, `config.go`, or `operations.go`.
* CI runs `go test`, **not** `go test -race` — and the concurrency path has a
  known race (see below), so running `go test -race ./...` locally may surface
  it.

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

1. **Data race in `MapObjects()` (X05/P05).** `database/legacy`
   `MapObjects()` returns the **live map** reference. In `main.go` the verify
   pass reads that map without holding the mutex while `WriteOne`/`DeleteOne`
   write it → fatal **"concurrent map read and map write"** under concurrency.
   If you touch this path, prefer `ListPaths()` (which copies under the mutex)
   or return a copy.

2. **Non-atomic `Commit()` / `NewDatabase()` (X05/N27).** Both write via
   `ioutil.WriteFile` directly to the target path — no temp file + rename, no
   fsync. Interruption corrupts the whole inventory.

3. **Stale / inconsistent Go version (C05/N33).** `go.mod` declares
   `go 1.26.0`; CI pins `1.25.x` (which is **below** go.mod). Both are behind
   the appspec SSOT (Go 1.27.5). If you bump Go, update **both** `go.mod` and
   the CI `setup-go` versions together.

4. **No CI quality gates yet.** There is no Makefile, and CI only runs
   markdownlint + `go test ./...` + goreleaser build/release. **Absent:**
   coverage gate, `-race`, golangci-lint, gosec, govulncheck, gitleaks, gremlins
   (mutation), go-arch-lint, e2e. Do **not** write docs or badges implying these
   exist.

5. **Deprecated dependencies (S13).** `github.com/pkg/errors`,
   `gopkg.in/cheggaaa/pb.v1`, and stdlib `io/ioutil` are deprecated. Migrate
   only if your task is dependency cleanup.

6. **Flat, non-layered layout (A01/A03).** `package main` + `database/legacy` +
   `utils/concurrent`. No `cmd/`/`domain/`/`application`/`infrastructure`
   layering, no `internal/`, no arch-gate.

7. **Security defects.** DB written **0644** (should be 0600); symlinks followed
   with no canonicalization/O_NOFOLLOW (symlink-escape + TOCTOU); filenames
   printed raw to stdout (ANSI injection). No HITL/backup for `--delete-missed`.

---

## Coding conventions observed

* **Language / style:** Go. Follow `gofmt` formatting. There is no enforced
  linter in CI yet, but keep code idiomatic.
* **Config:** parsed centrally in `newConfig()` (`config.go`) via `cosiner/flag`
  into a **typed struct** with `names`/`usage` tags. Add new flags there, not in
  business logic. Note `newConfig()` is not unit-tested yet.
* **Logging / output:** stdlib `log` for fatal errors + `fmt.Printf` for
  user-facing status lines, colored with `fatih/color`. Do **not** introduce
  logrus without a deliberate decision (the project currently uses stdlib).
* **Output tags:** `[INFO]`, `[OK]`, `[FAIL]`, `[MISS]`, `[CALCULATED]`,
  `[WARN]`/`[NOTE]`, plus a final summary block. Preserve these in user-facing
  output.
* **Concurrency:** `golang.org/x/sync/errgroup` with `SetLimit`; counters updated
  with `sync/atomic`. Be careful around `MapObjects()` (see defects).
* **Tests:** `stretchr/testify` `suite`/`require`. Add tests for any code you
  change, following the existing suite style.

---

## Planned but not yet implemented

* A **Makefile** / build-system interface (R07) and target **CI quality gates**
  (coverage ≥ 85% hand-written, `-race`, golangci-lint, gosec, govulncheck,
  gitleaks, gremlins, go-arch-lint, e2e). These are a **separate, later
  effort** — they are intentionally **not** present today, and documentation
  must not claim they are.

---

## Sub-agent note

If you need architectural clarification beyond what is documented here, flag it
in your report for the orchestrator to dispatch an architectural briefing —
do **not** spawn sub-agents yourself.
