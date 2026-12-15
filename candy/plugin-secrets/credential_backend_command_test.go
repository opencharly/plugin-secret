package secrets

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSecretsSetBackendWithoutBus(t *testing.T) {
	for _, tt := range []struct {
		backend string
		wantRC  int
	}{
		{backend: "keyring", wantRC: 1},
		{backend: "config", wantRC: 0},
		{backend: "auto", wantRC: 0},
	} {
		t.Run(tt.backend, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", dir)
			t.Setenv("CHARLY_SECRET_BACKEND", tt.backend)
			t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path="+filepath.Join(dir, "no-bus"))
			resetDefaultStore()
			t.Cleanup(resetDefaultStore)

			const sample = "synthetic-fixture-not-a-token"
			rc := cliMain([]string{"set", "probe", "sample", sample})
			if rc != tt.wantRC {
				t.Errorf("secrets set exit = %d, want %d", rc, tt.wantRC)
			}
			path := filepath.Join(dir, "charly", "config.yml")
			if tt.wantRC != 0 {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Errorf("keyring failure must leave no fallback config, stat err = %v", err)
				}
				if val, source := resolveStoreChain("probe", "sample"); val != "" || source != "unavailable" {
					t.Error("unavailable keyring did not report an unavailable, empty result")
				}
				return
			}
			got, err := (&ConfigFileStore{}).Get("probe", "sample")
			if err != nil || got != sample {
				t.Errorf("expected synthetic fixture in allowed config backend: %v", err)
			}
		})
	}
}
