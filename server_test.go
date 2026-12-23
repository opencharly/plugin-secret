package secret

import (
	"reflect"
	"testing"

	"github.com/opencharly/sdk/plugintest"
	"github.com/opencharly/spec/spec"
)

func TestABindingHoldsTheNameAlone(t *testing.T) {
	plugin := plugintest.Start(t, "./cmd/serve", nil)
	for _, config := range []spec.Opaque{{}, {"src": "/etc/app/token"}} {
		got, failed := plugintest.Bind(t.Context(), t, plugin, spec.BindInput{
			Need:        spec.BindNeed{Type: "secret", Name: "openai-key", Config: config},
			Provided_by: "web",
			Deployment:  "web",
		})
		if want := (spec.Opaque{"secret": map[string]any{}, "name": "openai-key"}); failed != "" || !reflect.DeepEqual(got, want) {
			t.Errorf("with %v: bound %v, error %q, want %v", config, got, failed, want)
		}
	}
}
