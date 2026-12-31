// Command serve runs the plugin as a process of its own, on the descriptors core hands it.
package main

import (
	secret "github.com/opencharly/plugin-secret"
	"github.com/opencharly/spec/transport"
)

func main() { transport.Serve(secret.NewServer()) }
