package lease

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// WriteAll creates files and writes contents.
func WriteAll(dir string, files map[string]string) error {
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err := writeOne(path, body); err != nil {
			return err
		}
	}
	return nil
}

func writeOne(path, body string) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		cerr := f.Close()
		if err == nil {
			err = cerr
		}
	}()
	if _, err := io.WriteString(f, body); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
