package schema

import "github.com/opencharly/spec/schema"

// #SecretType — the row of the capability type `secret` (D-SECVAL-1). Its value comes from the secret driver the
// machine's own settings select, so no node provides one (D-SECVAL-1), and an entry never holds a value.
#SecretType: {
	key:  schema.#Name
	need: {}
	use:  #SecretUse
}

// #SecretUse — `src` is the host file the value is read from, instead of the secret driver (D-SECVAL-2). A file
// the host lacks leaves the use unbound (D-SECVAL-2).
#SecretUse: {
	src?: schema.#HostPath
}
