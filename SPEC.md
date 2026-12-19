# SPEC — checksum

**Authorship declaration (C09):** `Authorship: hand-written`. This is a
hand-written, human-authored Go CLI. The coverage gate applicable to hand-written
code is **≥ 85%** (C09/N67); the current test suite does **not** meet this and no
coverage gate is enforced (see §10 CI/CD). Because the content is hand-written,
the README AI-Generated disclaimer is **not** required (D10/N68 N/A).

> **Orientation of this document.** This SPEC documents the project **as it is
> today** (the current, as-is implementation). It is **not** a target/aspirational
> spec: where a mechanism (a CI gate, a Makefile, a layered layout) is
> **absent**, this document says so explicitly instead of pretending it exists.
> Target quality gates are planned separately and are deliberately **not** listed
> as present here.

---

## 1. Overview

`checksum` is a **short-lived, user-invoked command-line utility** that records
file **length, SHA-1 and SHA-256** digests in a JSON "database" file and later
verifies that the files have not changed, reporting OK / FAIL / MISS per file. It
also scans a data directory for **new** files that match a filename pattern and
adds them to the database automatically.

Primary responsibilities:

1. **Verify** — for every path already in the database, re-compute length, SHA-1
   and SHA-256 and compare against the stored values.
2. **Add / index** — walk a data directory and insert files matching a pattern
   that are not yet present in the database.
3. **Maintain** — optionally remove entries whose files have disappeared
   (`--delete-missed`).

**Who calls it:** a human operator from a shell (a one-shot CLI; there is no
daemon, no listener, and no service). The only supported distribution is a
compiled binary produced by goreleaser (or a locally built binary from master).

**External systems:** **none.** The tool touches only the local filesystem — a
JSON database file (app-owned state) and the data directory being scanned
(`--datadir`). There is **no outbound HTTP** and no integration with any external
service.

---

## 2. Repository & CI

- **Repository host & full path (R05):** `github.com/teran/checksum`
  (module path in `go.mod`: `github.com/teran/checksum`). Public GitHub repo.
- **CI provider decision (R06):** **GitHub Actions** — the native CI of the
  repository host. Recorded workflows: `.github/workflows/verify.yml` (push to
  `master` / pull requests) and `.github/workflows/release.yml` (tags `v*`).
- **Default branch (R02):** `master`.
- **Language (C02GO):** Go.
- **License (D08):** `LICENSE` present at repo root — **GPL-2.0** (recorded
  explicitly; the appspec default of Apache-2.0 does **not** apply here).

### Versions (C05 / N33 — as-is, with a known mismatch)

| Component          | Actual (as-is) | appspec SSOT (`reference/versions.md`) | Status                                                                                       |
| ------------------ | -------------- | -------------------------------------- | -------------------------------------------------------------------------------------------- |
| Go (`go.mod`)      | `go 1.26.0`    | **1.27.5**                             | **stale** — below the SSOT (N01GO/N33)                                                       |
| Go (CI `setup-go`) | `1.25.x`       | `1.27` (minor)                         | **stale and inconsistent** — CI pins **below** `go.mod` (1.25 < 1.26), a known inconsistency |

> **Honest note.** CI pins Go **1.25.x** while `go.mod` declares `go 1.26.0`. The
> CI version is **older** than the module's declared minimum, which is
> inconsistent and would be a defect per C05/N33. Recorded as-is; not yet fixed.

### Dependencies (C05)

Direct dependencies (`go.mod`), as-is:

- `github.com/cosiner/flag v0.5.2` — flag parsing (typed struct + `names` tags).
- `github.com/fatih/color v1.19.0` — colored console output.
- `github.com/pkg/errors v0.9.1` — error wrapping (**deprecated** upstream).
- `github.com/stretchr/testify v1.12.1` — test suite/assertions.
- `golang.org/x/sync v0.25.0` — `errgroup` (concurrency).
- `gopkg.in/cheggaaa/pb.v1 v1.0.28` — progress bar (**deprecated** — the `v1`
  API is unmaintained).

Indirect: `mattn/go-colorable`, `mattn/go-isatty`, `mattn/go-runewidth`,
`rivo/uniseg`, `go.yaml.in/yaml/v3`, `golang.org/x/sys`.

`go.sum` is committed. Deprecations (S13): `pkg/errors`, `pb.v1`, and the use of
`io/ioutil` (deprecated in Go stdlib since 1.16) are noted as current-state
defects.

---

## 3. Class

**Class: CLI (Q02).** A short-lived, user-invoked binary.

- **Artefacts (B01/B02/B06):** a **binary** produced by **goreleaser**
  (`.goreleaser.yaml`). No container image (a container image is **optional** for
  the CLI class, B03; none is built here — no `Dockerfile` exists).
- **Build metadata (B02):** embedded via goreleaser ldflags
  (`-X main.appVersion={{.Version}} -X main.buildTimestamp={{.Date}}`). Non-tag
  / master builds get goreleaser's `{{.Version}}` (a SNAPSHOT-style version from
  goreleaser). The binary default (`appVersion = "No version specified(probably
trunk build)"`) is replaced at release/build time.
- **Build-system interface (R07) — PRESENT.** A **`Makefile`** at the repo root
  is the standard, language-agnostic build interface, parameterized by
  `APP_CLASS=cli` / `APP=checksum` (single-application repo → `make + tools`,
  R10). It provides the mandatory targets `build`, `test`, `lint`, `mutation`
  plus convenience `fmt` / `clean`. CI binds to `make <target>` instead of raw
  language commands (N31 resolved). **Honest scoping (as-is):** `make test` =
  `go test ./...` (no `-race` / coverage gate — separate later effort); `make
lint` = `go vet ./...` + a `gofmt` check (golangci-lint / gosec /
  govulncheck / go-arch-lint are a separate effort, not installed); `make
mutation` is **declared** for interface completeness but **not** bound in CI
  and fails honestly (clear message, non-zero exit) when gremlins is absent (the
  mutation gate is a separate effort). Optional targets `container-image` and
  `e2e` are **not** declared (no Dockerfile, no e2e tests — N31).

---

## 4. Function

**N/A.** `checksum` is not an MCP server, REST service, or proxy. It has **no
function branch** — there is no protocol surface, no tools/endpoints, no
request/response handling, and no network listener. The only "surface" is the
CLI flag set (§5 Config).

---

## 5. Architecture

**A01 — current layout (as-is).** The project uses a **flat** layout, which is
acceptable for a single-purpose CLI but is **not** a layered DDD/Clean layout
(`cmd/` + `domain/` + `application/` + `infrastructure/` are absent). There is no
`internal/` visibility wrapper (no justification recorded — none needed for a
flat single-purpose CLI, but note it is not layered).

```text
checksum/
├── main.go                     package main — entrypoint / composition root
├── config.go                   package main — newConfig(): typed config + defaults
├── operations.go               package main — flength, generateActualChecksum, verify,
│                                              completeArgs, isApplicable, printVersion
├── database/
│   └── legacy/
│       └── database.go         package legacy — JSON DB: Schema/DataObject, mutex-guarded
│                               ReadOne/WriteOne/DeleteOne/Count/ListPaths/MapObjects, Commit
│       └── database_test.go    package legacy — test suite (happy path)
└── utils/
    └── concurrent/
        └── writer.go           package concurrent — concurrent multi-writer over io.Writers
        └── writer_test.go      package concurrent — test suite (happy path)
```

- **Composition root / entrypoint:** `main.go` `func main()`. Wiring: parse config
  (`newConfig()`), open the DB (`database.NewDatabase`), compile the pattern regex
  (`regexp.Compile`), then run the verify pass and/or the new-files scan, then
  `db.Commit()` and print a summary.
- **Entrypoint wiring (as-is):**
  1. `cfg := newConfig()`; if `--complete`, print shell-completion candidates and
     return; if `--progressbar`, force `SkipOk`.
  2. Open DB (`database.NewDatabase`), compile `--pattern`.
  3. Verify pass (unless `--generate-checksums-only`): snapshot keys via
     `db.MapObjects()`, sort, fan out over an **`errgroup` with
     `SetLimit(cfg.Concurrency)`**; per file stat → fill missing length/hashes →
     `verify()` → `db.WriteOne`/`db.DeleteOne` as needed; counters are
     `atomic`-updated. Then `wg.Wait()`.
  4. New-files scan (if `--datadir`): `filepath.Walk`, `isApplicable()`, hash and
     `db.WriteOne` each new file.
  5. `db.Commit()` (write JSON to disk), print summary counts.
- **Config (A05 — as-is):** collected in **one** isolated function,
  `newConfig()` in `config.go`, into a **typed struct** (`config` with typed
  fields), parsed by `cosiner/flag` `ParseStruct`. Business logic receives the
  typed config; config is **not** scattered through business code (N66 N/A).
  Validation is minimal: `--database` required (help+exit if empty), concurrency
  defaults to `runtime.NumCPU()`, pattern defaults to a raw-photo-extension regex.
  `newConfig()` is **not** unit-tested in isolation (current-state gap; A05
  expects config unit tests).
- **Error handling (as-is):** `log.Fatalf` / `panic` / `log.Fatal` /
  `os.Exit(1)`. Fatal errors terminate the process; there is no graceful
  structured error propagation.
- **Outbound HTTP:** **none** (P01 N/A). No network client, no User-Agent, no
  SSRF surface.

### Known defects in the current architecture (recorded as-is)

- **Flat, non-layered layout (A01):** no arch-gate enforces boundaries (A03 gap).

The following three defects were previously present and are now **FIXED**:

- **Data race (X05/P05) — FIXED.** `MapObjects()` previously returned the live
  `map` reference, so verify workers read it without the mutex while
  `WriteOne`/`DeleteOne` wrote to it → fatal "concurrent map read and map
  write". `MapObjects()` now returns a **deep copy** (a new map with each
  `*DataObject` cloned) built under the lock.
- **Non-atomic write (X05/N27) — FIXED.** `Commit()`/`NewDatabase()` previously
  wrote via `ioutil.WriteFile` directly to the target path (no temp+rename, no
  fsync). Both now write through a new `atomicWriteFile` helper (temp file in
  the same dir → write → fsync → close → `os.Rename`).
- **Global package-level mutex (LIB02-style) — FIXED.** `database/legacy` moved
  from a package-global `sync.Mutex` to a **per-instance** `mu sync.Mutex`
  field on `Database`.

---

## 6. Security

**Security class: CLI (Q02 → CLI profile).** The CLI profile codes apply:
CLI01–CLI06. Because the tool stores no secrets, most of the SEC axis and many
CLI codes are **N/A** (documented below).

### Baseline (S01–S06, S11–S14) — as-is

- **S01 TLS / HTTPS:** N/A — no network surface; TLS is never implemented in-app.
- **S02 / SEC no secret leakage:** N/A — the tool handles **no secrets or
  credentials** (no API keys, no tokens). The SEC axis (SEC01–SEC05) is therefore
  N/A. No struct carries sensitive fields; nothing is redacted because there is
  nothing sensitive.
- **S03 read → write/update → delete ordering:** the CLI surface is a flat flag
  set, not a grouped tool list; ordering is not applicable to a flag-only CLI.
- **S04 filesystem scoping / ALLOW_SYMLINKS:** **NOT implemented.** The tool
  accesses the filesystem with no `ALLOW_DIRS` scope and no symlink policy. Paths
  come from the operator (`--database`, `--datadir`) and from the DB. Symlinks in
  the scanned tree are followed by `filepath.Walk` + `os.Stat`/`os.Open` with no
  canonicalization / `O_NOFOLLOW` / open-then-verify → symlink-escape risk (see
  S14). Recorded as a current-state defect.
- **S05 findings fixed, not suppressed:** no security scanners run (see §10), so
  no findings pipeline exists.
- **S06 internal (Forgejo) local package names:** N/A — this is a **public
  GitHub** repo using a public path (`github.com/teran/checksum`), which is
  correct for public repos.
- **S11 shell/SQL/URL concatenation:** N/A — no shell exec, SQL, or URL handling.
  The shell-completion script invokes `checksum --complete` via `echo` in a shell
  script, but the Go binary itself never builds shell/SQL/URL strings.
- **S12 human-in-the-loop for destructive operations:** **Partial.** `checksum`
  never auto-executes a shell; the only "destructive" action is `--delete-missed`
  (removing DB entries for files that no longer exist) and overwriting the DB on
  commit. There is **no confirmation prompt** for `--delete-missed` and **no
  backup** before commit. Recorded as-is.
- **S13 supply-chain caution:** `go.sum` is committed (good), but there are **no
  CI dependency/SAST audits** (no govulncheck, no gosec) and deprecated
  dependencies are in use (`pkg/errors`, `pb.v1`, `io/ioutil`). Recorded in §10.
- **S14 domain security audit:** embedded verbatim below.

### CLI class profile (CLI01–CLI06) — as-is

- **CLI01 secrets not in argv (SEC03):** N/A — there are no secrets to pass.
- **CLI02 env-driven config, no secrets in defaults:** config is **flag-driven**
  (`cosiner/flag`), not env-driven; defaults contain no secrets. N/A for secrets.
- **CLI03 redact sensitive output (SEC02):** N/A — no secrets in output;
  output is file paths + status tags. (See ANSI injection risk below.)
- **CLI04 config file permissions (S22):** the state DB is written with mode
  **0600** (owner-only). The initial create in `NewDatabase` and every
  `Commit()` (including the atomic temp file) use 0600 — the former 0644
  defect (N59/S22) is fixed.
- **CLI05 no shell injection (S11):** the Go binary performs no shell exec → N/A.
- **CLI06 no plaintext secret persistence (N69):** N/A — no secrets are persisted
  at all. The DB stores only file metadata (length + hashes), not secrets.

### Domain security audit (S14) — VERBATIM

> **Trust model:** a local CLI with three trust zones (operator, process,
> filesystem split into semi-untrusted `--datadir` + app-owned state DB). No
> network surface → SSRF/TLS N/A; no credentials → the entire SEC axis is N/A.
>
> **Attack vectors:**
>
> - [HIGH] Symlink escape (S04/S28/N03): os.Stat+os.Open follow symlinks from
>   filepath.Walk with no canonicalization/O_NOFOLLOW/open-then-verify; a hostile
>   tree can read out-of-scope files (e.g. /etc/shadow).
> - [HIGH] TOCTOU (S28): between os.Stat (length) and os.Open (hash).
> - [MED] ANSI injection (S18): filenames printed raw to stdout.
> - [MED] Supply-chain (S13/C05/C03): go.sum committed but no CI gates
>   configured; deprecated deps (pkg/errors, pb.v1, io/ioutil).
> - [LOW] --delete-missed without backup; panics.
> - [FIXED] Data race (X05/P05): MapObjects() returns a deep copy under the
>   lock — resolved.
> - [FIXED] Non-atomic write (X05/N27): Commit()/NewDatabase() write via
>   atomicWriteFile (temp+rename+fsync) — resolved.
> - [FIXED] Permissions (S22/N59): DB (create + commit + temp file) now written
>   0600 — resolved.
> - [FIXED] Global package-level mutex (LIB02): moved to a per-instance `mu` on
>   Database — resolved.
>
> **Documented non-issues:** no secrets (N69 N/A — at-rest encryption not
> required; the 0600 + atomic-write controls are now implemented); no ReDoS (Go
> regexp is RE2); no SSRF; JSON decode is safe (no eval/XXE).

### Data sensitivity classification (S14 §3)

| Data class                                          | Sensitivity                                                                       | Confidentiality                    | Integrity                                                                 | Availability                                                           |
| --------------------------------------------------- | --------------------------------------------------------------------------------- | ---------------------------------- | ------------------------------------------------------------------------- | ---------------------------------------------------------------------- |
| File metadata (length, SHA-1, SHA-256, mtime) in DB | **Low / Public-ish** (integrity check data)                                       | not required (no secrets)          | **required** — tampering would mask file changes; idempotent upsert (X02) | durability — DB must not be corrupted (now guaranteed by atomic write) |
| Filenames / paths scanned & stored                  | **Low** (user's own paths)                                                        | not required                       | —                                                                         | —                                                                      |
| The scanned file _contents_                         | **Low** — only their hashes are stored; contents are read transiently for hashing | contents never persisted or logged | hash must be accurate                                                     | —                                                                      |

Derived controls: no encryption at rest needed (no secrets; X04 N/A on
encryption); the DB is now written **atomically** (temp+rename via
`atomicWriteFile`) with **0600** permissions (both implemented). Destructive
`--delete-missed` should still have an operator confirmation (S12).

---

## 7. Data & state

- **X01 state model decision:** **Stateful.** The app persists its state **outside
  a single session** — a JSON file ("database") that records, per file path, the
  `length`, `sha1`, `sha256` and `modified` timestamp. State lives at the path
  given by `--database` (operator-specified).
- **X02 write idempotency:** **Satisfied.** `WriteOne(path, …)` is an **upsert
  keyed by the file path** (`Schema.Data[path] = data`), so repeated runs never
  create duplicate entries for the same path. (N25 N/A.)
- **X04 persistence:** storage is a **single JSON file** (`database/legacy`),
  written with mode **0600**, containing a `Schema{data, modified}` map.
  **No migrations / versioning** of the schema (there is no schema version field).
  **Encryption at rest:** not required (no secrets — see §6). Access: the whole
  file is loaded into memory at open and rewritten on `Commit()`.
- **X05 concurrency:**
  - **In-memory:** all DB methods are guarded by a **per-instance `mu
sync.Mutex`** on `Database`; the verify pass uses an `errgroup` with
    `SetLimit`.
  - **MapObjects data race — FIXED:** `MapObjects()` returns a **deep copy** (a
    new map with each `*DataObject` cloned) built under the lock, so concurrent
    `WriteOne`/`DeleteOne` no longer race with readers of the returned map.
  - **Non-atomic Commit — FIXED:** `Commit()`/`NewDatabase()` write through the
    `atomicWriteFile` helper (temp file + fsync + `os.Rename`), so interruption
    can no longer corrupt the state (N27).

---

## 8. Logging

**Current state — honest.** Logging uses the **Go standard library `log`** plus
**`fmt.Printf`** for user-facing status lines (with `fatih/color` ANSI coloring).
There is **no** structured logger (logrus is **not** used, contrary to the Go
profile L01GO; this is recorded as a current-state gap).

- Output is human-oriented: `[INFO]`, `[OK]`, `[FAIL]`, `[MISS]`,
  `[CALCULATED]`, `[WARN]`/`[NOTE]` tags with colors, and a final summary block.
- Errors on the fatal path use `log.Fatalf` / `panic`.
- **No secrets** are ever logged (L05 holds trivially — there are no secrets).
- L03/L04/L06–L12 (env-driven log path/format, banners, request correlation,
  access/surface logs) are **N/A** for a CLI with no network surface; B05 startup
  banner is not emitted as a log line (the binary prints informational lines, not
  a structured banner).

---

## 9. Metrics / Observability

**N/A.** `checksum` is a **CLI**, not a server. The O-codes (O01–O04: metrics,
pprof, probes on a separate observability address) apply **only** to the
network-reachable server class and are therefore **not applicable** here (N32
N/A). There is no metrics endpoint, no Prometheus exposure, no profiling server.

---

## 10. CI/CD — current state (honest)

**CI provider (R06):** GitHub Actions. Workflows:

- `.github/workflows/verify.yml` — on push to `master` / pull requests:
  `markdownlint` + `lint` (`make lint`: `go vet ./...` + gofmt) + `unittests`
  (`make test`: `go test ./...` on Go 1.25.x) + `build` (`make build`:
  `goreleaser build --snapshot --clean`).
- `.github/workflows/release.yml` — on tags `v*`: `markdownlint` + `unittests`
  (`make test`) + `build` (`make build`), then `goreleaser release --clean` (the
  tag release step uses goreleaser directly).

**Semantic pipeline actually implemented (as-is):**
`markdownlint → lint (make lint) → test (make test) → build (make build)` on
PR/push, plus goreleaser release on tags. **Nothing more.** The `mutation` make
target exists for interface completeness but is **not** wired into CI (separate
later effort).

**Quality gates that are NOT present (documented honestly — target gates are
planned but not yet implemented):**

| Mechanic                          | Code            | Current state                                                                                                                                                                                             |
| --------------------------------- | --------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Makefile / build-system interface | R07/N31         | **Present** — `Makefile` (`build`/`test`/`lint`/`mutation`/`fmt`/`clean`); CI binds to `make <target>` (N31 resolved). `mutation` declared but not wired into CI (honest — gremlins is a separate effort) |
| Coverage gate                     | C01/C09/N06/N67 | **Not present** — `go test ./...` has no `-cover`, no threshold, no failure                                                                                                                               |
| Race detector                     | C04GO           | **Not present** — CI runs `make test` (plain `go test ./...`), not `go test -race`                                                                                                                        |
| Linter (golangci-lint)            | C03GO           | **Not present** — no golangci-lint; `make lint` runs only `go vet` + a `gofmt` check                                                                                                                      |
| SAST (gosec)                      | C05GO           | **Not present**                                                                                                                                                                                           |
| Dependency audit (govulncheck)    | C06GO           | **Not present**                                                                                                                                                                                           |
| Secret scan (gitleaks)            | C03/N28         | **Not present**                                                                                                                                                                                           |
| Mutation (gremlins)               | C08GO/C02/N15   | **Not present** — `make mutation` target is declared but not configured (gremlins not installed) and not run in CI                                                                                        |
| Arch-gate (go-arch-lint)          | C07GO/A03       | **Not present** (and layout is flat, not layered)                                                                                                                                                         |
| e2e                               | C04/T02/C09GO   | **Not present** — no e2e tests, no harness                                                                                                                                                                |
| shellcheck (conditional)          | C07             | No shell scripts in repo besides a completion snippet; **not run**                                                                                                                                        |
| markdownlint                      | D-codes         | **Present** — run in both workflows                                                                                                                                                                       |

**Test suite (T01/T03) — current state:** tests exist for `database/legacy`
(`database_test.go`) and `utils/concurrent` (`writer_test.go`). There are **no
tests** for `main.go`, `config.go`, or `operations.go`. The database suite now
includes **race tests** (`TestConcurrentMapObjectsAndWriteOne`,
`TestConcurrentReadDuringCommit`) that pass under `go test -race`, but **CI
still runs only `make test` (plain `go test ./...`)** — the race detector is not
part of CI. Tests are
hermetic (touch only temp files / in-memory buffers; no network), so T03
hermeticity holds, but coverage is far below the hand-written threshold and no
gate enforces it.

**Version consistency (C05/N33):** Go is stale vs SSOT and CI pins **below**
`go.mod` (see §2) — a recorded defect.

**R08 provider portability:** CI uses GitHub-provided abstractions
(`secrets.GITHUB_TOKEN`, goreleaser action); no literal external hostnames or
secrets are hardcoded. N/A for registries (no image).

---

## 11. Docs

- **D02 SPEC & AGENTS strictly English:** this SPEC and `AGENTS.md` are in
  English.
- **D01 README language:** **English** (user chose EN; public GitHub repo is
  auto-EN).
- **D09 startup artifact order:** `AGENTS.md → SPEC.md → README.md` (this
  branch).
- **D03/D10 AI disclaimer:** **Not required** — hand-written codebase.
- **D04 badges:** README carries the existing **Verify**, **Go Report Card**, and
  **Go Reference** badges. **No** coverage/mutation/SAST badges are added (those
  mechanisms do not exist yet — adding such badges would be dishonest).
- **Community files — current state (as-is):**
  - `LICENSE` — present (GPL-2.0). ✓ (D08)
  - `CODE_OF_CONDUCT.md` — **MISSING** (D05/N39 — current state: not present).
  - `CONTRIBUTING.md` — **MISSING** (D06/N40 — current state: not present).
  - `SECURITY.md` — **MISSING** (D07/N41 — current state: not present).
- `.github/dependabot.yml` is present (weekly gomod updates).
- `contrib/complete.d/checksum` — a bash/zsh completion script for the CLI.

---

## Appendix — Conformance summary (current-state gaps flagged)

Criteria that this SPEC honestly documents as **not met** in the current
implementation (target gates are planned separately, not claimed here):

- **R07 / N31** — RESOLVED: a Makefile build-system interface is present and CI binds to `make <target>`. The `mutation` target is declared but not wired into CI (gremlins gate is a separate later effort).
- **C01 / C09 / N06 / N67** — no coverage gate; suite far below 85%.
- **C03GO** — no golangci-lint. **C04GO** — no `-race`.
- **C05GO** — no gosec. **C06GO** — no govulncheck. **C03 / N28** — no gitleaks.
- **C08GO / C02 / N15** — no mutation gate. **C07GO / A03** — no arch-gate.
- **C04 / T02 / C09GO** — no e2e. **C05 / N33 / N01GO** — stale Go; CI < go.mod.
- **A01 / A03** — flat, non-layered layout; no arch-gate.
- **S04 / S28 / N03** — no ALLOW_DIRS / symlink handling; symlink-escape risk.
- **S18** — ANSI injection via raw filename output.
- **D05 / N39, D06 / N40, D07 / N41** — missing community files.
- **L01GO / N04GO** — stdlib `log`/`fmt` instead of a structured logger.
- **S12** — no HITL/backup for `--delete-missed`.
