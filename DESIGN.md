# DESIGN.md — plugin-secret: the type `secret`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the type `secret`, which this repository serves. Its rules have ids of their own, `D-SECVAL-<n>`, and cite
the umbrella's ids where a general rule answers too.

**D-SECVAL-1 The type `secret` is sealed: it has `sealed: true`, a `key` that says where the secret is, and
`read`, which answers it under `is` as one text; it has no `want`.** So that secrets can come from several
sources, the `key` holds the program that prints the secret, and each source is a word whose plan provides
values of that type.

**D-SECVAL-2 Only the `read` of its type has the secret itself; the `key` never holds it.** The hash of a
secret's mark is made of the plugin that serves the type, of the `key` and of the place where it is read (D-VALUE-7), so
another source is another mark. A program gets a secret through `stdin` or from a file (D-SECRET-2).

**D-SECVAL-3 A secret comes into being outside of charly: a person gives a new one to a program that is
connected to the terminal (`attach`), such as that of a keyring, so charly never sees it.** A password that
somebody writes as a plain text is a text like any other, and charly does not notice it.

**D-SECVAL-4 A `default` never stands in for a type that is `sealed` (`invalid`, D-VALUE-5); the type stands
under `need`, `provide`, `take` and `refer`, never in a check.**

## Shapes

`schema/secret.cue` holds `#SecretType` and `#SecretUse`; the type is served by this plugin's release, used
under `need`, `provide`, `take` and `refer`, never in a check (D-SECVAL-4).
