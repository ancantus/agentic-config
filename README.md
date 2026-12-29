# agentic-config

[![CI](https://github.com/ancantus/agentic-config/actions/workflows/ci.yml/badge.svg)](https://github.com/ancantus/agentic-config/actions/workflows/ci.yml)

Source of truth for global agent configuration, plus a small cross-platform
tool that deploys it to every coding-agent CLI used via T3 Code (and direct
CLI invocation) on Linux, Windows, and WSL.

## Contents

| Path | Purpose |
| --- | --- |
| `AGENTS.md` | Global instructions deployed to every provider CLI. |
| `skills/` | Skills (`<name>/SKILL.md`) deployed to each provider's skills directory. |
| `mcp/` | Per-provider MCP server definitions (future). Each provider has a different config format, so these will need transforms/merges, not plain copies. |
| `providers.toml` | Draft map of provider -> global config destinations. To be verified per provider. |

## Planned tool

```
agentic-config deploy    # install/update the global config on this machine
agentic-config status    # report missing / in-sync / drifted per provider
agentic-config update    # redeploy the payload baked into this binary
```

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

- The payload (`AGENTS.md`, `providers.toml`, `skills/`) is baked into the
  binary with `go:embed`. `--source <checkout>` reads a checkout from disk
  instead (development; links point straight into the checkout).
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
