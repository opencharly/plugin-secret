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
- The software gets each secret as an environment variable: `openai-key` is `OPENAI_KEY`.

Run `charly box validate` in the repository's root to check the entry.

## The command `charly secrets`

The command and the credential store are the plugin in `candy/plugin-secrets/`.

The plugin owns the credential store (Secret Service / config-file backends) and
the GPG `.secrets` surface. It speaks the Secret Service directly over
`github.com/godbus/dbus/v5` through one client shared by reads, writes and
deletes — no keyring library is needed here or in charly's core, and
`keyring_collection_label` pins all three. It is served **out-of-process** — charly's loader fetches
this repo, host-builds the provider binary, and serves it over go-plugin gRPC (or
runs the host-installed `/usr/lib/charly/plugins` binary on a project-less host).

It provides two capabilities:

- **`verb:credential`** — the externalized credential-store backend (not a check
  verb). Charly forwards every `CredentialStore` method (get/set/delete/list/name),
  the env-less resolve, the doctor keyring health probe, and the keyring re-probe
  over go-plugin gRPC. Every core credential consumer resolves
  `secret_require`/`secret_accept`/VNC/`enc` passphrases exactly as before.
- **`command:secrets`** — `charly secrets …` (`list`/`get`/`set`/`delete`/`import`/
  `export`/`migrate-secrets` + the `gpg` subgroup). Charly dispatches it by
  `syscall.Exec`'ing this binary in CLI mode, so it owns real terminal stdio:
  secure password prompts, `$EDITOR` for `secrets gpg edit`, and live `gpg`
  shell-outs all reach the real terminal.

## What it provides

| Capability | Surface |
|---|---|
| `verb:credential` | the credential-store backend over gRPC |
| `command:secrets` | the `charly secrets` CLI via the `syscall.Exec` path |

## How to use it

```bash
charly secrets list
charly secrets set MY_KEY
charly secrets get MY_KEY
charly secrets gpg edit
```

## Layout

- `candy/plugin-secrets/` — the plugin module: `command.go` (the CLI),
  `store.go` / `config_store.go` / `credential_*.go` (the backends),
  `secrets_gpg.go` (the GPG `.secrets` surface), `plugin.go` / `provider.go`,
  `schema/credential.cue`, `cmd/serve/main.go`.
- `charly.yml`, `plugin.go`, `schema/`, `cmd/serve/` — the type `secret`.
- `.github/workflows/tag-on-merge.yml` — the CalVer tag at every merge commit.

## Related

- Owning skill: `/charly-build:secrets` — the `charly secrets` surface, Secret
  Service, and GPG `.secrets` management this plugin owns.
- `/charly-internals:plugin` — the out-of-process plugin model.
- [`opencharly/charly`](https://github.com/opencharly/charly) — the charly CLI.
