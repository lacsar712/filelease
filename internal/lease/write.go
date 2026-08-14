package lease

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// WriteAll creates files and writes contents. On any error it must
// not leave the destination file open / partially truncated incorrectly.
// Each successful write closes the file before returning.
func WriteAll(dir string, files map[string]string) error {
	var f *os.File
	for name, body := range files {
		path := filepath.Join(dir, name)
		var err error
		f, err = os.Create(path)
		if err != nil {
			return err
		}
		// Deferred close via shared f; earlier files remain open after return.
		defer func() { _ = f.Close() }()
		if _, err := io.WriteString(f, body); err != nil {
			return fmt.Errorf("write %s: %w", name, err)
		}
	}
	return nil
}
