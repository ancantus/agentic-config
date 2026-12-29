# Overlay

Some providers need extra instructions or their own variant of a skill.
Give that provider a directory here:

```
overlay/
  claude/
    AGENTS.md
    skills/
      my-skill/
        SKILL.md
```

The directory name is the provider name from `providers.toml`.

For instructions, deploy appends `AGENTS.md` from the provider directory
to the base `AGENTS.md` under the heading
`## Provider-specific instructions for <provider>`. Without that file the
provider gets the base text unchanged.

For skills, a `skills/<name>/SKILL.md` directory under the provider
directory deploys to that provider only, on top of the global skills. An
overlay skill with the same name as a global skill merges over it file
by file. Global files the overlay does not name stay in place for that
provider. An overlay file with the same path as a global file wins.

Rules:

- The provider name must exist in `providers.toml`. An overlay directory
  for an unknown provider fails payload loading with an error.
- An empty or whitespace-only `AGENTS.md` counts as no instructions
  overlay. A skill directory without `SKILL.md` deploys nothing, same as
  the rule for global `skills/`.
- Only the layout above counts. This README file is ignored, as are other
  files and subdirectories.
- On Linux the composed instructions and overlay skills are generated
  into the payload store at deploy time so copies can reflink from them.
  Edit the base, overlay, or skill files and deploy again to update that
  provider. Other platforms copy the bytes directly.
