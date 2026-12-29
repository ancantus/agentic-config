# Overlays

Add one optional file per provider to give that provider extra instructions:

```
overlays/
  claude.md
  codex.md
```

The file name is the provider name from `providers.toml`. Deploy appends the
file to the base `AGENTS.md` under the heading
`## Provider-specific instructions for <provider>`. That provider's deployed
instructions file holds the base text plus the overlay. Providers without a
file get the base text unchanged.

Rules:

- The provider name must exist in `providers.toml`. An overlay for an
  unknown provider fails payload loading with an error.
- An empty or whitespace-only overlay file counts as no overlay.
- Only top-level `<provider>.md` files count. This README file is ignored,
  as are other files and subdirectories.
- In `--source` mode the composed file is generated into the payload store
  at deploy time. Edit the base or overlay file and deploy again to update
  that provider.

Example `overlays/claude.md`:

```
- Prefer short answers with no preamble.
```
