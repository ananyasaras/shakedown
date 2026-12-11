package experiment

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLogReaderReadsDirectoryOrArchive(t *testing.T) {
	const name, content = "logs/0000-stressed.log", "boom\n"
	plain, packed := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(plain, "logs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(plain, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(packed, logArchive))
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	err = tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(content))})
	if err == nil {
		_, err = tw.Write([]byte(content))
	}
	if err := errors.Join(err, tw.Close(), gz.Close(), f.Close()); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{plain, packed} {
		read, err := logReader(dir)
		if err != nil {
			t.Fatal(err)
		}
		if b, err := read(name); err != nil || string(b) != content {
			t.Errorf("read = %q, %v", b, err)
		}
		if _, err := read("logs/missing.log"); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("missing log: err = %v", err)
		}
	}
}
