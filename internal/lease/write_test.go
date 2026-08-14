package lease_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"example.com/filelease/internal/lease"
)

func TestWriteAllRoundTrip(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{}
	for i := 0; i < 40; i++ {
		files[fmt.Sprintf("f%02d.txt", i)] = "v"
	}
	if err := lease.WriteAll(dir, files); err != nil {
		t.Fatal(err)
	}
	for name := range files {
		path := filepath.Join(dir, name)
		if err := os.Remove(path); err != nil {
			t.Fatalf("remove %s: %v (file still open?)", name, err)
		}
	}
}
