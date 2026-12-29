# Skills

One directory per skill, each containing a `SKILL.md`:

```
skills/
  my-skill/
    SKILL.md
```

The deploy tool copies (or links) each skill directory into every targeted
provider's global skills directory. Provider locations are listed in
`../providers.toml` — several still need verification against each CLI.
