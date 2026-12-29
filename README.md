# agentic-config

[![CI](https://github.com/ancantus/agentic-config/actions/workflows/ci.yml/badge.svg)](https://github.com/ancantus/agentic-config/actions/workflows/ci.yml)

Source of truth for global agent configuration, plus a small cross-platform
tool that deploys it to every coding-agent CLI used via T3 Code (and direct
CLI invocation) on Linux, Windows, and WSL.

## Contents

| Path | Purpose |
| --- | --- |
| `AGENTS.md` | Global instructions deployed to every provider CLI. |
| `overlay/` | Optional per-provider overlays: `overlay/<provider>/AGENTS.md` appended to `AGENTS.md` for that provider, plus per-provider skills under `overlay/<provider>/skills/`. See `overlay/README.md`. |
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

- The payload (`AGENTS.md`, `providers.toml`, `skills/`, `overlay/`) is
  baked into the binary with `go:embed`. `--source <checkout>` reads a
  checkout from disk instead (development; copies come from the checkout).
- A provider with an `overlay/<provider>/AGENTS.md` file receives the base
  instructions plus that file appended under a heading. Skills under
  `overlay/<provider>/skills/` deploy to that provider only and replace a
  same-named global skill for that provider. Everything deploys as a copy
  (see below). On Linux, overlay copies reflink from files staged in the
  payload store (`payload/overlay/<provider>/`), so in `--source` mode
  any payload edit needs a redeploy. See `overlay/README.md`.
- Embedded payloads are materialised to `~/.config/agentic-config/payload/`
  on Linux, so copies can reflink from real files, composed overlay files
  included.
- Linux/WSL: copies. Where the filesystem supports reflinks (btrfs, XFS),
  a copy is a copy-on-write clone of the source file and costs no extra
  space until edited. Filesystems without reflink support fall back to a
  plain copy. Windows: plain copies (provider paths are home-relative,
  overridable per provider in `providers.toml` via
  `instructions_windows` / `skills_dir_windows`).
- Deploys overwrite silently. A manifest
  (`~/.config/agentic-config/manifest.json`) tracks deployed skills so
  skills removed from this repo are deleted on redeploy — unmanaged skills
  in target dirs are never touched.
- `status` compares deployed content against the effective payload for
  each provider (base plus overlay where one applies); exit 1 if anything
  is missing or drifted.

Decisions and rationale: [docs/decisions.md](docs/decisions.md).
