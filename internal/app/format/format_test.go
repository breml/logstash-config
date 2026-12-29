package format

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWriteToSourceOnlyWhenChanged(t *testing.T) {
	dir := t.TempDir()
	unchanged := filepath.Join(dir, "unchanged.conf")
	changed := filepath.Join(dir, "changed.conf")
	input := []byte("input{stdin{}}")
	if err := os.WriteFile(changed, input, 0o600); err != nil {
		t.Fatal(err)
	}

	// Use stdout mode as the reference for the in-place formatter.
	var out bytes.Buffer
	if err := New(&out, false).Run([]string{changed}); err != nil {
		t.Fatal(err)
	}
	if out.Len() == 0 || bytes.Equal(out.Bytes(), input) {
		t.Fatal("expected a change to the unformatted input")
	}
	if err := os.WriteFile(unchanged, out.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	past := time.Unix(1000000000, 0)
	if err := os.Chtimes(unchanged, past, past); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(unchanged)
	if err != nil {
		t.Fatal(err)
	}

	var stdout bytes.Buffer
	if err := New(&stdout, true).Run([]string{unchanged, changed}); err != nil {
		t.Fatal(err)
	}
	if stdout.Len() != 0 {
		t.Errorf("unexpected output: %q", stdout.String())
	}
	for _, path := range []string{unchanged, changed} {
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, out.Bytes()) {
			t.Errorf("%s: got %q, want %q", path, got, out.Bytes())
		}
	}
	after, err := os.Stat(unchanged)
	if err != nil {
		t.Fatal(err)
	}
	if !after.ModTime().Equal(before.ModTime()) {
		t.Errorf("unchanged file rewritten: mtime changed from %s to %s", before.ModTime(), after.ModTime())
	}
}
