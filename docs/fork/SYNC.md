# Upstream Sync, CI & Fork Release Playbook

## 1. Git Topology & Remotes

- `upstream`: `https://github.com/haierkeys/fast-note-sync-service.git` (read-only upstream source, default branch `master`).
- `origin`: `https://github.com/gitCypress/fast-note-sync-service.git` (writable fork repository, `git config remote.pushDefault origin`).
- **One-time setup on a fresh clone:**
  - Add upstream if missing:
    `git remote add upstream https://github.com/haierkeys/fast-note-sync-service.git`
  - Unshallow history if cloned shallowly so 3-way `git merge` and `git merge-base` work reliably:
    `git fetch --unshallow --no-tags upstream`
  - Fetch upstream release tags into an isolated namespace to avoid colliding with fork tags:
    `git fetch --no-tags upstream "refs/tags/*:refs/upstream-tags/*"`
  - Enable `rerere` with manual review:
    `git config rerere.enabled true`
    `git config rerere.autoupdate false`

## 2. Upstream Merge Procedure

Use **merge-based syncs** on a dedicated sync branch, and **preserve the merge commit** when landing to `master` (never squash-merge a sync PR, or the next sync loses upstream ancestry). Reserve `rebase` for unpublished local topic branches only.

1. **Create sync branch & verify ancestry:**
   - Read `<old-sha>` from [docs/fork/upstream.lock](upstream.lock).
   - Fetch upstream (`git fetch --no-tags upstream master`) and resolve `<new-sha>` (target upstream tag or `upstream/master`).
   - Verify `git merge-base --is-ancestor <old-sha> <new-sha>`.
2. **Merge & inspect diff:**
   - `git checkout -b sync/upstream-<tag-or-sha> master`
   - `git merge --no-ff <new-sha>`
   - Inspect all upstream changes since `<old-sha>`:
     `git diff --name-status -M <old-sha> <new-sha>`
3. **Cross-check registry & workflows:**
   - Run `node --test scripts/fork-tripwires.test.mjs` (enforces bidirectional parity between `docs/fork/patches/DS-*.json` and live `FORK-PATCH` / `FORK-OWNED` markers).
   - Compare changed upstream paths against every `docs/fork/patches/DS-*.json` (`upstreamAnchors` and `watchPaths`).
   - Check `.github/workflows/` for any newly added or changed upstream workflows that lack an actor/repository guard and should be disabled in the fork.
4. **Run verification gates (even if zero Git conflicts occurred):**
   - Local lightweight checks:
     - `node --test scripts/fork-tripwires.test.mjs`
     - `node --test oauth-sidecar/security.test.cjs oauth-sidecar/device.test.cjs`
   - Compile-intensive Go checks — do **NOT** run these locally (including via local Docker containers); let GitHub Actions (`.github/workflows/ci.yml` and `.github/workflows/ghcr-images.yml`, which have ample free quota) run:
     - `go test -p 2 -timeout 10m ./...`
     - `go build .`
     - Every Go check listed in active `docs/fork/patches/DS-*.json` records.
5. **Produce Audit Table & advance lock:**
   - In the sync PR/commit summary, include an audit table with one row per `DS-NNN`:
     `| ID | Upstream Anchors/WatchPaths Touched | Checks Run | Result | Disposition (retain / adapt / retire) |`
   - Retire a `DS-NNN` patch ONLY after verifying upstream's replacement passes the same behavioral test.
   - Update [docs/fork/upstream.lock](upstream.lock) to `<new-sha>` in the same sync PR.

## 3. CI & Workflow Trimming

Do NOT delete or heavily rewrite upstream `.github/workflows/*.yml` files (this creates noisy merge conflicts on every sync). Instead:

1. **Upstream workflow guards:**
   - `release.yml`, `alpha-release.yml`, and `mirror-to-cnb.yml` already guard jobs with `if: github.actor == 'haierkeys'`.
   - **`build-fnos-fpk.yml` does NOT have an actor or repository guard** and triggers on `release: [published]`. Disable it once on the fork if you publish GitHub Releases without building fnOS packages:
     `gh workflow disable build-fnos-fpk.yml --repo gitCypress/fast-note-sync-service`
2. **Fork-owned workflows:**
   - `.github/workflows/ci.yml` (`DS-001`): runs fork tripwires, `oauth-sidecar` security/device tests, `go test ./...`, and `go build`.
   - `.github/workflows/ghcr-images.yml` (`DS-004`): runs the test gate and publishes multi-arch container images (`ghcr.io/gitcypress/fast-note-sync-service` and `ghcr.io/gitcypress/fast-note-sync-oauth-sidecar`) on `master` pushes and version tags.

## 4. Container & Release Delivery

- **Container registry target:** `docker/Dockerfile`, `docker/docker-compose.yaml`, `oauth-sidecar/Dockerfile`, and `.github/workflows/ghcr-images.yml` (`DS-004`) publish images to `ghcr.io/gitcypress/*`.
- **Versioning discipline:** When tagging fork releases, avoid colliding with upstream tag names unless intentionally cutting a matching release, and verify that `.github/workflows/ghcr-images.yml` tests pass before publishing.
