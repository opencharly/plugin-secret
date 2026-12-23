# plugin-secret

The capability type `secret`: a value, such as a token, that a node is given by name.

## What it provides

- `type:secret` — an entry of `need:` or `use:` that names a secret. charly reads its value when it is used, from
  the secret driver that the machine's own settings select. The value is never written in a repository, an image or
  charly's state.

## Use it

The type is built into charly, so a repository's `charly.yml` names it directly.

```yaml
notes:
  description: Answers questions about your notes.
  need:
    secret:
      openai-key: {}
  use:
    secret:
      search-key: {src: ~/.config/notes/search-key}
```

- Under `need:`, the deployment does not start without the secret.
- Under `use:`, it starts without it. `src`, optional, is a file on the host that holds the value, in place of the
  secret driver; without the file the secret is left out.
- An entry has no field for the value itself, and charly refuses a `charly.yml` that writes one.
- The software gets each secret as an environment variable: `openai-key` is `OPENAI_KEY`.

Run `charly box validate` in the repository's root to check the entry.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-secret/plugin-secret/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
