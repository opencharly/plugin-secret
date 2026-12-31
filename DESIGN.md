# DESIGN.md — plugin-secret: the type `secret`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the capability type `secret`, which this repository serves. Its rules have ids of their own, `D-SECVAL-<n>`.

**D-SECVAL-1 The capability type `secret` is a value, such as a token, that a node is given by name.** A
node names a secret under `need:`, and the deployment does not start without it, or under `use:`, and it
starts without it. charly reads its value when it is used, from the secret driver that the machine's own
settings select; the value is never written in a repository, an image or charly's state. No node provides a
secret. The entry names it by its `key`, a `#Name`, and under `need:` it carries no subfields. The type is
built into charly, so a repository's `charly.yml` names it directly.

**D-SECVAL-2 An entry has no field for the value itself, and charly refuses a `charly.yml` that writes
one.** `use` may name `src`, a file on the host that holds the value, in place of the secret driver; without
the file the secret is left out.

**D-SECVAL-3 The software gets each secret as an environment variable: `openai-key` is `OPENAI_KEY`.**

## Shapes

`schema/secret.cue` holds `#SecretType` with its `key`, `need` and `use`, and `#SecretUse` with `src`.
