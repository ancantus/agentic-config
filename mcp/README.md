# MCP server configurations (future)

Not deployed yet. Providers store MCP servers in different files and
formats, examples:

- OpenCode: `mcp.servers` in `opencode.json`
- Codex: `[mcp_servers]` in `~/.codex/config.toml`
- Claude Code: `mcpServers` in `~/.claude.json`
- Gemini: `mcpServers` in `~/.gemini/settings.json`

So MCP deployment will mean merging/transforming definitions into each
provider's existing config (preserving its auth and unrelated settings),
never overwriting whole files. Entries here will be defined later.
