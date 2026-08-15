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
	for name, body := range files {
		path := filepath.Join(dir, name)
		f, err := os.Create(path)
		if err != nil {
			return err
		}
		if _, err := io.WriteString(f, body); err != nil {
			_ = f.Close()
			return fmt.Errorf("write %s: %w", name, err)
		}
		// Close each file eagerly so it is released before WriteAll returns;
		// a shared deferred close would leak earlier files' handles until GC.
		if err := f.Close(); err != nil {
			return fmt.Errorf("close %s: %w", name, err)
		}
	}
	return nil
}
