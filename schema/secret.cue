package schema

import "github.com/opencharly/spec/schema"

// #SecretType — the row of the type `secret`: sealed, with the `key` that says where the secret is and `read`
// that answers it under `is` as one text (D-SECVAL-1). The `key` holds the program that prints the secret, and
// each source is a word whose plan provides values of that type (D-SECVAL-1); only the `read` has the secret
// itself (D-SECVAL-2).
#SecretType: {
	key:  schema.#Name
	need: {}
	use:  #SecretUse
}

// #SecretUse — `src` is the host file the value is read from; each source is a word whose plan provides values
// of this type (D-SECVAL-1), and a program gets a secret through `stdin` or from a file (D-SECVAL-2).
#SecretUse: {
	src?: schema.#HostPath
}
