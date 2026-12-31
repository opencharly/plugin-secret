// Package secret serves the capability type `secret`: a value a node is given by name, such as a token.
//
// Core calls NewServer in its own process for the copy its binary carries, and cmd/serve starts the
// same server as a process of its own.
package secret

import (
	"github.com/opencharly/sdk"
	pb "github.com/opencharly/spec/proto"
)

// NewServer is the plugin's method-table server. A binding of a secret holds its name and never its value
// (D-SECRET-1): the driver of the deployment reads the value from core when it applies the binding.
func NewServer() pb.CharlyServer {
	return sdk.NewTypeServer("github.com/opencharly/plugin-secret", "secret", sdk.BindName)
}
