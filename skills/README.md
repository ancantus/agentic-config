# Skills

One directory per skill, each containing a `SKILL.md`:

```
skills/
  my-skill/
    SKILL.md
```

The deploy tool copies (or links) each skill directory into every targeted
provider's global skills directory. Only directories containing `SKILL.md`
are deployed; loose files directly under `skills/` are ignored. Provider
locations are listed in `../providers.toml` — Pi and Antigravity skills dirs
are verified; OpenCode/Codex/Claude skills dirs still need confirmation
against each CLI when the first real skill lands (see `../docs/decisions.md`).
