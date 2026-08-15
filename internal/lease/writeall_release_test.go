package lease_test

import (
	"os"
	"path/filepath"
	"testing"

	"example.com/filelease/internal/lease"
)

// TestWriteAllFilesRemovableAfterReturn asserts that once WriteAll returns
// successfully, every file it wrote is already closed and can be removed by
// the caller immediately via os.Remove, without Windows reporting
// "The process cannot access the file because it is being used by another
// process".
func TestWriteAllFilesRemovableAfterReturn(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	files := map[string]string{
		"a.txt": "contents of a",
		"b.txt": "contents of b",
		"c.txt": "contents of c",
		"d.txt": "contents of d",
	}

	if err := lease.WriteAll(dir, files); err != nil {
		t.Fatalf("WriteAll returned error: %v", err)
	}

	// Verify content correctness while we're at it.
	for name, body := range files {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatalf("ReadFile %s: %v", name, err)
		}
		if string(got) != body {
			t.Fatalf("content mismatch for %s: got %q want %q", name, got, body)
		}
	}

	// The core regression check: every file must be removable immediately
	// after WriteAll returns success.
	for name := range files {
		path := filepath.Join(dir, name)
		if err := os.Remove(path); err != nil {
			// Surface the Windows-specific "in use" condition explicitly so a
			// failure reads as the file-lease bug rather than a generic error.
			if os.IsPermission(err) {
				t.Fatalf("remove %s: %v (file still open / being used by another process)", name, err)
			}
			t.Fatalf("remove %s: %v", name, err)
		}
	}
}
