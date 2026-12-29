# MCP server configurations (out of scope for now)

**Out of scope.** MCP is firmly deferred: this repo is public, and MCP
deployment would need a secret-injection design (e.g. env-var references
substituted at deploy time, never literal secrets in the repo) before it
can be considered. Don't do partial MCP work until that design exists.

For context, providers store MCP servers in different files and formats,
examples:

- OpenCode: `mcp.servers` in `opencode.json`
- Codex: `[mcp_servers]` in `~/.codex/config.toml`
- Claude Code: `mcpServers` in `~/.claude.json`
- Gemini: `mcpServers` in `~/.gemini/settings.json`

No deployment model has been decided — MCP was deferred during project
grilling ("future work, not sure how this would work yet") and later ruled
out of scope for now because of the public-repo/secret-injection problem.
If revisited, the likely candidate approach is merging/transforming
definitions into each provider's existing config, preserving auth and
unrelated settings, never overwriting whole files.

Open design questions for any future phase:

- Canonical source format here: one shared server list transformed per
  provider, or per-provider files?
- Secrets: this repo is public — only env-var/secret references may be
  stored, never literal tokens or credentialed URLs.
- Which servers are enabled for which providers (subsets per provider)?
- How `status` should report drift for individual merged keys.
- Preserving existing file formatting/comments when merging (especially
  Codex's TOML config).
