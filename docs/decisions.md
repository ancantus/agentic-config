# Decisions

## Batch 1 (2026-12-29)

| Decision | Choice |
| --- | --- |
| Language/runtime | **Go binary** — single cross-compiled binary, no runtime needed per machine. Note: Go toolchain is not yet installed on this Fedora machine (`dnf` available). |
| OS targeting | **Current OS only** — running in WSL/Linux deploys Linux homes; running on Windows deploys `%USERPROFILE%` homes. No cross-deploy to `/mnt/c/...`. |
| Deploy method | **Hybrid** — symlinks on Linux/WSL, copies on Windows; `status` compares hashes either way. |
| Provider selection | **Explicit `enabled` flag** per provider in `providers.toml`. No auto-detection. Exact v1 enabled set: TBD (batch 2). |
| Skills | **Deployed as-is everywhere** — each `<name>/SKILL.md` directory verbatim; per-provider transforms only if a provider proves to need them. |
| MCP | **Future work, model undecided** — how (or whether) to merge server definitions into each provider's existing config is an open design question, not yet agreed. |

## Batch 2 (2026-12-29)

| Decision | Choice |
| --- | --- |
| Providers v1 | **Codex, OpenCode, Claude, Pi, Antigravity/Gemini** enabled. Copilot excluded. |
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

## As built (v1)

- Payload store: `~/.config/agentic-config/payload/`, manifest:
  `~/.config/agentic-config/manifest.json` (same layout on Windows under
  `%USERPROFILE%\.config\agentic-config\`).
- Windows provider paths: home-relative suffixes mirror the Linux layout;
  per-provider `instructions_windows` / `skills_dir_windows` overrides exist
  in `providers.toml` for any provider that differs. Not yet verified on a
  real Windows machine.
- Remote: public `github.com/ancantus/agentic-config`, created and pushed
  at scaffold time; v1 pushed after the build verified. Go toolchain was
  installed user-locally at `~/opt/go` on the Fedora dev machine.

## Open questions

- MCP design (future): layout in `mcp/`, per-provider transforms/merges.
- Verify Windows paths and copy-mode behaviour on a real Windows machine.
- Per-provider skills-dir paths for OpenCode/Codex/Claude still taken from
  docs conventions — re-verify against each CLI at first real use.
