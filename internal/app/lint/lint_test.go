package lint

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunContinuesAfterMissingFile(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.conf")
	invalid := filepath.Join(dir, "invalid.conf")
	if err := os.WriteFile(invalid, []byte("input {"), 0o600); err != nil {
		t.Fatal(err)
	}

	err := New(false).Run([]string{missing, invalid})
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, filename := range []string{missing, invalid} {
		if !strings.Contains(err.Error(), filename) {
			t.Errorf("expected error to mention %q, got: %v", filename, err)
		}
	}
}
