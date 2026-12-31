# DESIGN.md — plugin-secret: the type `secret`

The umbrella `DESIGN.md` holds the laws and the rules general to every word, and its Secrets section — with
D-SECRET-1..6, D-VALUE-5 and D-VALUE-7 — holds the design of the type `secret`. This repository serves that
type; this file holds only what is specific to it.

**D-SECVAL-1 This plugin serves the type `secret`.** Its schema shapes stand in `schema/secret.cue`
(`#SecretType`, `#SecretUse`); the code leg reshapes them to the umbrella's sealed type
(opencharly/plugin-secret#31).

## Shapes

`schema/secret.cue` holds `#SecretType` and `#SecretUse`.
