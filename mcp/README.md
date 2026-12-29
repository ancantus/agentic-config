# MCP server configurations (future)

Not deployed yet. Providers store MCP servers in different files and
formats, examples:

- OpenCode: `mcp.servers` in `opencode.json`
- Codex: `[mcp_servers]` in `~/.codex/config.toml`
- Claude Code: `mcpServers` in `~/.claude.json`
- Gemini: `mcpServers` in `~/.gemini/settings.json`

How MCP deployment will work is **not yet decided** (explicitly deferred
during project grilling: "future work, not sure how this would work yet").
Candidate approach: merge/transform definitions into each provider's
existing config, preserving auth and unrelated settings, never overwriting
whole files.

Open design questions for that phase:

- Canonical source format here: one shared server list transformed per
  provider, or per-provider files?
- Secrets: this repo is public — only env-var/secret references may be
  stored, never literal tokens or credentialed URLs.
- Which servers are enabled for which providers (subsets per provider)?
- How `status` should report drift for individual merged keys.
- Preserving existing file formatting/comments when merging (especially
  Codex's TOML config).
