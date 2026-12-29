# agentic-config

[![CI](https://github.com/ancantus/agentic-config/actions/workflows/ci.yml/badge.svg)](https://github.com/ancantus/agentic-config/actions/workflows/ci.yml)

Source of truth for global agent configuration, plus a small cross-platform
tool that deploys it to every coding-agent CLI used via T3 Code (and direct
CLI invocation) on Linux, Windows, and WSL.

## Contents

| Path | Purpose |
| --- | --- |
| `AGENTS.md` | Global instructions deployed to every provider CLI. |
| `overlays/` | Optional per-provider instruction overlays (`<provider>.md`), appended to `AGENTS.md` for that provider only. See `overlays/README.md`. |
| `skills/` | Skills (`<name>/SKILL.md`) deployed to each provider's skills directory. |
| `mcp/` | Out of scope for now (public repo; would need a secret-injection design first). Context only — see `mcp/README.md`. |
| `providers.toml` | Provider -> global config destinations, gated by `enabled`. Some paths verified against provider docs/local installs; see `docs/decisions.md`. |

## Usage

```
agentic-config deploy    # install/update the global config on this machine
agentic-config status    # report missing / in-sync / drifted per provider
agentic-config update    # redeploy the payload baked into this binary

Flags for all subcommands:
  --only <provider>      only target this provider (repeatable)
  --source <dir>         read payload from a checkout instead of the embedded payload
```

## Next steps

Prioritized handoff list (fill in the `AGENTS.md` template, add a first real
skill and verify each provider loads it, add automated tests, verify the
Windows path; MCP is out of scope): see
[docs/decisions.md](docs/decisions.md#next-steps-handoff-2026-12-29).

## Building and installing

CI runs on every pull request: `gofmt` formatting check, golangci-lint
(see `.golangci.yml`), and vet/test/build for Linux + Windows. These checks
are required on `main`.

Requires a Go toolchain (tested with Go 1.27):

```sh
make build          # ./bin/agentic-config
make build-windows  # cross-compile ./bin/agentic-config.exe
make install        # build + copy to ~/bin/agentic-config
```

## How deployment works

- The payload (`AGENTS.md`, `providers.toml`, `skills/`, `overlays/`) is
  baked into the binary with `go:embed`. `--source <checkout>` reads a
  checkout from disk instead (development; links point straight into the
  checkout, except overlay providers as below).
- A provider with an `overlays/<provider>.md` file receives the base
  instructions plus that file appended under a heading. On symlink
  platforms the composed file lives in the payload store
  (`payload/overlays/<provider>.md`), so in `--source` mode base and
  overlay edits need a redeploy to reach overlay providers. Providers
  without an overlay keep linking straight to `AGENTS.md`. See
  `overlays/README.md`.
- Embedded payloads are materialised to `~/.config/agentic-config/payload/`
  on symlink platforms so providers can symlink to real files.
- Linux/WSL: provider files are symlinks into the payload. Windows: copies
  (provider paths are home-relative, overridable per provider in
  `providers.toml` via `instructions_windows` / `skills_dir_windows`).
- Deploys overwrite silently. A manifest
  (`~/.config/agentic-config/manifest.json`) tracks deployed skills so
  skills removed from this repo are deleted on redeploy — unmanaged skills
  in target dirs are never touched.
- `status` compares content hashes and link targets; exit 1 if anything is
  missing or drifted.

Decisions and rationale: [docs/decisions.md](docs/decisions.md).
