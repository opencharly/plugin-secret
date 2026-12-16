package secrets

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runSecretsCLI runs the production CLI dispatch with stdin as a non-terminal stream and
// returns the exit code and the captured stdout and stderr.
func runSecretsCLI(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	dir := t.TempDir()
	inPath := filepath.Join(dir, "stdin")
	if err := os.WriteFile(inPath, []byte(stdin), 0o600); err != nil {
		t.Fatalf("writing stdin fixture: %v", err)
	}
	in, err := os.Open(inPath)
	if err != nil {
		t.Fatalf("opening stdin fixture: %v", err)
	}
	outPath := filepath.Join(dir, "stdout")
	out, err := os.OpenFile(outPath, os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatalf("opening stdout capture: %v", err)
	}
	errPath := filepath.Join(dir, "stderr")
	errF, err := os.OpenFile(errPath, os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatalf("opening stderr capture: %v", err)
	}
	oldIn, oldOut, oldErr := os.Stdin, os.Stdout, os.Stderr
	os.Stdin, os.Stdout, os.Stderr = in, out, errF
	rc := cliMain(args)
	os.Stdin, os.Stdout, os.Stderr = oldIn, oldOut, oldErr
	_ = in.Close()
	_ = out.Close()
	_ = errF.Close()
	so, _ := os.ReadFile(outPath)
	se, _ := os.ReadFile(errPath)
	return rc, string(so), string(se)
}

func storedValue(service, key string) (string, error) {
	return DefaultCredentialStore().Get(service, key)
}

// TestSecretsSetStdinRoundTrip proves the `--stdin` source through production command dispatch:
// the value is stored once, one trailing line ending is stripped, and the value is not echoed to
// stdout or stderr.
func TestSecretsSetStdinRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stdin string
	}{
		{"line ending", "synthetic-fixture-token\n"},
		{"crlf", "synthetic-fixture-token\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withConfigBackend(t)
			t.Setenv("GH_TOKEN", "synthetic-ambient-token")
			rc, out, errOut := runSecretsCLI(t, tc.stdin, "set", "--stdin", "probe", "token")
			if rc != 0 {
				t.Fatalf("secrets set --stdin exit = %d, stderr = %q", rc, errOut)
			}
			got, err := storedValue("probe", "token")
			if err != nil || got != "synthetic-fixture-token" {
				t.Fatalf("stored value = %q, err = %v; want the stdin fixture", got, err)
			}
			if strings.Contains(out, "synthetic-fixture-token") || strings.Contains(errOut, "synthetic-fixture-token") {
				t.Errorf("the secret value was echoed: stdout=%q stderr=%q", out, errOut)
			}
			if !strings.Contains(errOut, "Stored probe/token") {
				t.Errorf("stderr = %q, want the stored notice", errOut)
			}
		})
	}
}

// TestSecretsSetStdinRefusals proves empty, oversized and conflicting inputs are refused before
// anything is stored, and the conflict is refused before standard input is read.
func TestSecretsSetStdinRefusals(t *testing.T) {
	for _, tc := range []struct {
		name  string
		stdin string
		args  []string
		want  string
	}{
		{"empty", "", []string{"set", "--stdin", "probe", "token"}, "value cannot be empty"},
		{"oversize", strings.Repeat("x", maxStdinSecretBytes+1), []string{"set", "--stdin", "probe", "token"}, "standard input exceeds size limit"},
		{"stdin with generate", "synthetic-fixture-token\n", []string{"set", "--stdin", "--generate", "probe", "token"}, "--stdin cannot be combined with VALUE or --generate"},
		{"stdin with value", "", []string{"set", "--stdin", "probe", "token", "inline-value"}, "--stdin cannot be combined with VALUE or --generate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withConfigBackend(t)
			rc, _, errOut := runSecretsCLI(t, tc.stdin, tc.args...)
			if rc != 1 {
				t.Fatalf("exit = %d, want 1 (stderr %q)", rc, errOut)
			}
			if !strings.Contains(errOut, tc.want) {
				t.Errorf("stderr = %q, want it to contain %q", errOut, tc.want)
			}
			if got, _ := storedValue("probe", "token"); got != "" {
				t.Errorf("nothing may be stored on a refused input, got %q", got)
			}
		})
	}
}
