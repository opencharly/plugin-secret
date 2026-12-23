package secret

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestAUseNamesAHostFileAndNeverAValue(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#SecretUse": {
			`{}`:                              true,
			`{"src":"~/.config/app/token"}`:   true,
			`{"src":"/etc/app/token"}`:        true,
			`{"src":"token"}`:                 false,
			`{"value":"t0ken"}`:               false,
			`{"default":"t0ken"}`:             false,
			`{"src":"/etc/t","dst":"/run/t"}`: false,
		},
		"#SecretType.need": {`{}`: true, `{"src":"/etc/app/token"}`: false},
		"#SecretType.key":  {`"openai-key"`: true, `"OPENAI_KEY"`: false},
	})
}
