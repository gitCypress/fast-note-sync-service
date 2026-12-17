# Downstream Fork Governance

This repository (`gitCypress/fast-note-sync-service`) is a long-lived downstream soft-fork of `haierkeys/fast-note-sync-service`.
All upstream architecture and conventions still apply unless explicitly overridden below.

## 1. Fork Purpose & Scope Boundaries

- **Why this fork exists:** Carry focused personal/deployment extensions (generic REST OAuth resource support, OAuth security hardening and bounded JWKS caching, the standalone `oauth-sidecar` authorization server, and self-contained Docker/GHCR delivery) while staying cleanly mergeable with `haierkeys/fast-note-sync-service`.
- **Externalize volatile & secret data:** Never hardcode deployment domains, OAuth client secrets, signing keys, issuer URLs, or personal user mappings in source code. Keep runtime configuration in `config/config.yaml` (documented defaults only) or environment variables.
- **Database & storage compatibility:** Avoid modifying upstream SQLite/GORM schema migrations for downstream-only features. Prefer isolated state or backward-compatible configuration so upstream migrations apply cleanly.
- **Keep upstream-worthy fixes upstream:** Generic bug fixes with no fork-specific policy should be contributed upstream rather than carried permanently as downstream patches.
- **No patch-queue reconstruction:** Never maintain a separate `.patch` directory or whole-file copies of upstream Go packages. Keep changes in Git history using standard merge commits (see [SYNC.md](SYNC.md)).

## 2. Code Organization & Upstream Alignment

- **Governance location:** Keep all fork governance docs, `upstream.lock`, and `patches/*.json` under `docs/fork/`.
- **Minimal upstream surface area:** Keep edits to upstream-owned Go files (`internal/config/`, `internal/middleware/`, `internal/oauth/`, `internal/routers/`) as small, self-contained hooks. Put substantial new downstream logic in fork-owned files (such as `internal/middleware/rest_oauth.go`, `oauth-sidecar/`, or `internal/downstream/<feature>/` for new self-contained packages).
- **Standalone sidecars & tooling:** Independent runtime components (such as `oauth-sidecar/`) live in their own top-level directory with isolated tests and container build definitions so they never conflict with upstream Go packages.
- **Workflow isolation:** Do not delete or rewrite upstream `.github/workflows/*.yml` files. Add fork-owned workflows (such as `ci.yml` and `ghcr-images.yml`) alongside them.

## 3. Traceability Markers (`rg`-Scannable)

Every downstream change MUST be discoverable via `rg` / `git grep` and validated by `scripts/fork-tripwires.test.mjs`:

- **Upstream-owned files (minimal integration points):** Add a single-line comment right above or beside the edit using language-appropriate syntax (`//` in Go/JS/TS, `#` in YAML/shell/Dockerfile/`.dockerignore`, `<!-- ... -->` in Markdown/SVG), with a real numeric ID (`DS-001`, never literal placeholder IDs in source):
  - Go / JS / TS: `// FORK-PATCH(DS-002): <concise invariant>`
  - YAML / Dockerfile / Shell: `# FORK-PATCH(DS-004): <concise invariant>`
  - Markdown: `<!-- FORK-PATCH(DS-002): <concise invariant> -->`
- **Downstream-owned files:** Add a single-line header comment at line 1 (or line 2 immediately after a shebang `#!/...` or XML `<?xml ...?>` declaration):
  - Go / JS / TS: `// FORK-OWNED(DS-002): <purpose>`
  - YAML / Dockerfile / `.dockerignore`: `# FORK-OWNED(DS-004): <purpose>`
  - Markdown / SVG: `<!-- FORK-OWNED(DS-002): <purpose> -->`
- **Strict JSON / binary / non-comment files:** Do not add invalid comments. Register binary fork-owned files in `ownedPaths` (verified for existence) and upstream non-comment files in `upstreamAnchors` using `anchorKind: "json-pointer"` (with a verifiable RFC 6901 `jsonPointer`) or `anchorKind: "file-exists"`.
- **Inventory scan:**
  `git grep -n -E "FORK-(PATCH|OWNED)\(DS-[0-9]+\)" -- ':!docs/fork'`

## 4. Compile-Time & Runtime Tripwires ("Compiles != Compatible")

Git reporting zero merge conflicts does NOT prove an upstream refactor preserved fork assumptions. Every `DS-NNN` change MUST include automated tripwires:

1. **Registry & marker parity (`scripts/fork-tripwires.test.mjs`):**
   - Run `node --test scripts/fork-tripwires.test.mjs` to enforce bidirectional parity between `docs/fork/patches/DS-*.json` and live `FORK-PATCH` / `FORK-OWNED` markers, validate `docs/fork/upstream.lock`, and confirm agent governance pointers remain intact.
2. **Boundary & regression tests:**
   - For Go downstream changes, add focused unit/boundary tests (`*_test.go`) covering real middleware, router, verifier, or config validation boundaries so disconnected wiring fails immediately under `go test ./...`.
   - For Node sidecar changes, add `node:test` regressions (`oauth-sidecar/*.test.cjs`) covering security, grant, and protocol boundaries.
3. **Build verification:**
   - Do **NOT** run compile-intensive Go builds or `go test ./...` locally (including inside local Docker containers). GitHub Actions (`.github/workflows/ci.yml` and `.github/workflows/ghcr-images.yml`) has ample free quota and is the designated environment for Go build/test verification.
   - Locally, only run lightweight Node checks: `node --test scripts/fork-tripwires.test.mjs` and (when sidecar code changes) `node --test oauth-sidecar/security.test.cjs oauth-sidecar/device.test.cjs`.

## 5. Mandatory Post-Change Registry (Leave-a-Trace Rule)

Before considering any downstream change complete, an AI agent or maintainer MUST:

1. Create or update `docs/fork/patches/DS-NNN.json` (one file per independently removable change; see [DS-000.example.json](patches/DS-000.example.json)).
2. Ensure every new fork-owned file carries `FORK-OWNED(DS-NNN)` and every edited upstream file carries `FORK-PATCH(DS-NNN)` (or is registered via `json-pointer` / `file-exists`).
3. Run `node --test scripts/fork-tripwires.test.mjs` to verify registry <-> source marker parity.
4. Run all affected `checks` listed in `DS-NNN.json` (or confirm they run in CI when local Go compilation is intentionally delegated to CI/build hosts).
5. Record the verification commands and results in the commit/PR body.
