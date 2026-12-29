# agentic-config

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

Status: scaffolding phase. Decided: Go binary with baked payload
(`go:embed`, `--source` override for development), current-OS-only
targeting, hybrid symlink/copy deployment, explicit per-provider enable
flags, skills deployed as-is and mirrored managed-only, `update` =
redeploy embedded payload, MCP deferred. See
[docs/decisions.md](docs/decisions.md).
