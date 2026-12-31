package schema

import "github.com/opencharly/spec/schema"

// #SecretType — the row of the type `secret`: `key` (a `#Name`), `need` and `use`. The design of the type is
// this repository's DESIGN.md (D-SECVAL-1) and the umbrella's Secrets rules (D-SECRET-1..6).
#SecretType: {
	key:  schema.#Name
	need: {}
	use:  #SecretUse
}

// #SecretUse — `src` is the host file the value is read from; without the file the use is unbound. The design of
// the type is this repository's DESIGN.md (D-SECVAL-1) and the umbrella's Secrets rules (D-SECRET-1..6).
#SecretUse: {
	src?: schema.#HostPath
}
