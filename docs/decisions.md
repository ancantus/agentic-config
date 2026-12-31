# Decisions

## Batch 1 (2026-12-29)

| Decision | Choice |
| --- | --- |
| Language/runtime | **Go binary** — single cross-compiled binary, no runtime needed per machine. (At decision time no Go toolchain was installed on the Fedora dev machine; Fedora's `golang` package was installed later the same day — see As built.) |
| OS targeting | **Current OS only** — running in WSL/Linux deploys Linux homes; running on Windows deploys `%USERPROFILE%` homes. No cross-deploy to `/mnt/c/...`. |
| Deploy method | **Hybrid** — symlinks on Linux/WSL, copies on Windows; `status` compares hashes either way. |
| Provider selection | **Explicit `enabled` flag** per provider in `providers.toml`. No auto-detection. Exact v1 enabled set: TBD (batch 2). |
| Skills | **Deployed as-is everywhere** — each `<name>/SKILL.md` directory verbatim; per-provider transforms only if a provider proves to need them. |
| MCP | **Future work, model undecided** — how (or whether) to merge server definitions into each provider's existing config is an open design question, not yet agreed. |

## Batch 2 (2026-12-29)

| Decision | Choice |
| --- | --- |
| Providers v1 | **Codex, OpenCode, Claude, Pi, Antigravity/Gemini** enabled. Copilot excluded at that time. Copilot CLI was enabled later; see batch 7. |
| Unverified paths | **Verify before enabling** each provider. |
| Source location | **Bake into binary if possible**, else fully relative. Go `embed` makes baking possible — exact model TBD (batch 3). |
| `update` | Pull + redeploy (abort on dirty tree). **Superseded by batch 3: redeploy embedded payload only.** |
| Deploy safety | **Overwrite silently** — no backups, no dry-run by default. |
| `status` | **Human table + exit code** — exit 1 when anything is missing/drifted. |
| Install | **`agentic-config` binary on PATH** (`~/bin` on Linux/WSL, `%USERPROFILE%\bin` on Windows). |

### Verification notes

- Gemini CLI global instructions: `~/.gemini/GEMINI.md` (Gemini CLI docs).
- Antigravity globals: standalone `~/.gemini/AGENTS.md` / `~/.gemini/GEMINI.md`
  (Antigravity docs, "Global rules") — so deploying to `~/.gemini/GEMINI.md`
  covers both. Deploy only one of the two names to avoid double-loading.
- Antigravity personal skills: `~/.gemini/config/skills/<skill>/` (Antigravity
  docs, "Where skills live"). Note `~/.agents/skills/` is its cross-tool dir.
- Pi: global context `AGENTS.md`/`CLAUDE.md` and skills both under
  `~/.pi/agent/` (verified in locally installed pi).

## Batch 3 (2026-12-29)

| Decision | Choice |
| --- | --- |
| Payload model | **Baked embed + `--source` override** — `AGENTS.md`, `skills/`, `providers.toml` embedded via `go:embed`; `--source <checkout>` reads from disk instead (development). |
| `update` | **Redeploy embedded payload** — reapplies baked content only; no git pull/rebuild. Supersedes batch 2's "pull + redeploy": pulling and rebuilding is a separate manual step. |
| Skills mirroring | **Mirror managed only** — a manifest of deployed skills lets `deploy` delete skills removed from the repo, while never touching skills it didn't deploy. |
| Provider filter | **`--only <provider>`** flag (repeatable) on deploy/status/update. |
| Remote | **Public GitHub: `github.com/ancantus/agentic-config`** (also the Go module path). Note MCP definitions added later may contain sensitive endpoints — keep secrets out of this repo. |

Consequence of baked + hybrid deployment: on Linux/WSL the embedded payload
must be materialised to a real directory on disk (payload store) for provider
files to symlink to; `--source` mode can symlink into the checkout directly.
Windows copies from the same payload.

## Batch 4 (2026-12-29)

| Decision | Choice |
| --- | --- |
| Overlays | **Per-provider files in `overlays/`** — one optional `<provider>.md` per provider, named after its `providers.toml` key. Some CLIs need extra advice the others do not. |
| Overlay composition | **Append** — the overlay goes after the base `AGENTS.md` under a `## Provider-specific instructions for <provider>` heading. No replace mode. Providers without an overlay get the base file byte-for-byte, as before. |
| Bad overlays | **Fail at load** — an overlay naming a provider absent from `providers.toml` aborts payload loading. An empty or whitespace-only overlay counts as no overlay. |
| Symlink targets | **Composed file in the store** — on symlink platforms an overlay provider links to `payload/overlays/<provider>.md` (generated at deploy time, in embedded and `--source` mode alike). Other providers keep their current target, so this change moves no existing links. Windows copies the composed bytes, as it copies the base today. |
| `--source` freshness | **Redeploy to refresh** — composed files are snapshots from deploy time. Editing the base or overlay file in a checkout does not update overlay providers until the next deploy, unlike base-only providers whose links point into the checkout. |

## Batch 5 (2026-12-29)

| Decision | Choice |
| --- | --- |
| Overlay layout | **`overlay/<provider>/` directories.** Supersedes the flat `overlays/<provider>.md` files from batch 4, which never shipped outside the feature branch. The provider directory holds `AGENTS.md` and, optionally, `skills/`. |
| Overlay skills | **Per-provider, on top of global.** `overlay/<provider>/skills/<name>/` deploys to that provider only. A same-named overlay skill merges over the global one file by file (overlay wins on a path collision, unnamed global files stay), so the overlay appends to the global deploy instead of replacing it. Manifest pruning tracks the effective per-provider skill set, so removing an overlay skill redeploys back to the global version. Skill directories deploy mirrored: stale files in a deployed skill dir are removed so the result hashes to the current payload. |
| Store layout | **Mirrored.** Composed instructions land at `payload/overlay/<provider>/AGENTS.md` and overlay skills at `payload/overlay/<provider>/skills/<skill>/`, regenerated at deploy time like the batch 4 composed files. |

Batch 4 composition and validation choices carry over unchanged.

## Batch 6 (2026-12-29)

| Decision | Choice |
| --- | --- |
| Deploy method everywhere | **Copies only. No symlinks.** Symlinking deployed files into the checkout or store surprised users (editing a deployed file edited the source) and forced per-mode rules in `status`. Linux/WSL and Windows now deploy identically. |
| Reflink | **FICLONE on Linux where supported, plain copy otherwise.** Implemented with `syscall.Syscall(SYS_IOCTL)` in `reflink_linux.go`, with no extra dependency. ext4, tmpfs, drvfs, and cross-device copies fall back to writing the payload bytes. Windows and other platforms plain-copy through the stub in `reflink_other.go`. |
| Embedded payload store | **Reflink staging only.** On Linux the embedded payload still materialises to `~/.config/agentic-config/payload/` so reflink has a real source file. In `--source` mode only composed overlay content stages there; everything else reflinks straight from the checkout. Windows materialises nothing. Stale store files from symlink-era deploys are unused and harmless. |
| Status | **One expectation.** Every artifact must be a regular file or directory whose bytes match the effective payload for that provider. No link-target checks remain, so switching between embedded and `--source` mode no longer reports drift by itself. A stale symlink where a copy belongs counts as drift. |

## Batch 7 (2027-01-01)

| Decision | Choice |
| --- | --- |
| Copilot CLI | **Enable as a provider.** Deploy global instructions to `~/.copilot/copilot-instructions.md` and skills to `~/.copilot/skills`, the personal customization paths documented for Copilot CLI. Existing overlays apply through the standard `overlay/copilot/` layout if Copilot-specific instructions or skills are needed. |

## As built (v1)

- Payload store: `~/.config/agentic-config/payload/`, manifest:
  `~/.config/agentic-config/manifest.json` (same layout on Windows under
  `%USERPROFILE%\.config\agentic-config\`).
- Windows provider paths: home-relative suffixes mirror the Linux layout;
  per-provider `instructions_windows` / `skills_dir_windows` overrides exist
  in `providers.toml` for any provider that differs. Not yet verified on a
  real Windows machine.
- Remote: public `github.com/ancantus/agentic-config`, created and pushed
  at scaffold time; v1 pushed after the build verified.
- Toolchain on the Fedora dev machine: Fedora-managed `golang` via `dnf`
  (`/usr/bin/go`, 1.27.5). A temporary tarball install at `~/opt/go` was
  used for the first build and fully removed the same day, along with its
  caches (`~/go`, `~/.cache/go-build`, `~/.config/go`).
- CI (added after v1, PR #1): `.github/workflows/ci.yml` runs `format`
  (gofmt check), `lint` (golangci-lint v2.16.0 via
  `golangci/golangci-lint-action@v10.0.0`, config `.golangci.yml`), and
  `build` (vet + test + Linux/Windows builds) on PRs and pushes to `main`.
  A branch ruleset on `main` (id 30767996, "main - PR + required CI
  checks") requires a PR plus all three checks, strict up-to-date branches;
  repo-admin bypass is enabled. The new lint config surfaced 4 errcheck
  findings in v1 code, fixed in PR #1.
- Deployed on the Fedora dev machine at handoff: binary at
  `~/bin/agentic-config`, payload store at
  `~/.config/agentic-config/payload/`, all five providers `in-sync`.
  The deployed `AGENTS.md` is still the TODO template — filling it in is
  next step 1 below. Note editing a provider symlink edits the store file,
  which the next `update`/redeploy overwrites; edit the repo file instead.
- CLI presence on the dev machine at handoff: `opencode`, `codex`, `pi`
  binaries present; `claude`, `gemini`, `antigravity` binaries absent
  (providers enabled in `providers.toml` regardless — destinations are
  created whether or not the CLI is installed); `copilot` is a stub that
  reports the CLI is not actually installed.
- Tests: the repo has no automated tests yet (`go test ./...` in CI
  compiles everything but runs zero tests). v1 was verified with a
  one-off sandbox script against a fake `$HOME` (not committed).

## Next steps (handoff, 2026-12-29)

In priority order:

1. **Fill in `AGENTS.md`** with real global instructions (replace the TODO
   template), then propagate: `make install` + `agentic-config update`,
   or `agentic-config deploy --source ~/projects/agentic-config`.
   Remember `update` alone does not pick up repo edits — the payload is
   baked at build time.
2. **Add the first real skill** under `skills/<name>/SKILL.md`, deploy, and
   confirm each provider actually loads it from the path in
   `providers.toml`. Skills dirs verified so far: Pi, Antigravity.
   Still to confirm against the CLIs: OpenCode, Codex, Claude.
3. **Add automated tests** for payload loading, provider selection,
   status comparisons, and manifest-managed skill deletion (temp `$HOME`).
4. **Verify on real Windows**: copy-mode deployment, per-provider Windows
   home-relative paths (set `*_windows` overrides in `providers.toml` where
   a provider differs), and `make install` equivalent (`%USERPROFILE%\bin`).
5. **MCP: out of scope for now, firmly down the line.** This repo is
   public and MCP deployment would require a secret-injection design
   (env references substituted at deploy time, never literal secrets)
   that does not exist yet. No partial MCP work until that design is
   done; see `mcp/README.md` for context and open questions. Do not
   assume a merge model was agreed.
6. **Optional:** GitHub release artifacts + install scripts for new
   machines (today each machine builds from a checkout and needs Go);
   a self-updating binary was *not* chosen (`update` = redeploy embedded).

## Known limitations

- **Overwrite silently**: no backups and no dry-run by default. Manual
  edits to deployed files (instructions or skills, any platform) are lost
  on the next deploy. Stale symlinks from pre-copy versions are replaced
  by copies.
- **Snapshots, not live links**: deployed files are copies taken at
  deploy time (reflinked on Linux where supported, plain copies
  elsewhere). Editing `AGENTS.md`, an overlay, or a skill in a
  `--source` checkout reports drift under `status` until you redeploy.
  Nothing live-links into a checkout any more.
- **update is not pull+rebuild**: it only reapplies the baked payload.
  Pulling the repo and running `make install` is a manual step.
- **Skills**: only directories containing `SKILL.md` deploy; loose files
  under `skills/` are ignored. Deleting a skill from the repo deletes the
  deployed copy only if this tool deployed it (manifest-tracked).
- **Deploy errors** (reported per provider, exit 1) if a destination path
  is an existing directory.
- **Admin bypass**: the `main` ruleset allows repo admins to bypass, so
  enforcement applies to normal pushes/PRs, not to an owner's emergency
  direct push.
