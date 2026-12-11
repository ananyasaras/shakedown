package experiment

import (
	"archive/tar"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
)

// logArchive is how published results store logs: one archive per experiment.
const logArchive = "logs.tar.gz"

// maxLog bounds what is read per file from an archive that may come from
// someone else.
const maxLog = 16 << 20

// logReader returns a function reading a run's log, by the name recorded in
// its Result, from the logs directory or from logs.tar.gz.
func logReader(dir string) (func(name string) ([]byte, error), error) {
	f, err := os.Open(filepath.Join(dir, logArchive))
	if errors.Is(err, os.ErrNotExist) {
		return func(name string) ([]byte, error) { return os.ReadFile(filepath.Join(dir, name)) }, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", logArchive, err)
	}
	// Read into memory and never unpack to disk, so entry names cannot be
	// used to write outside the directory.
	logs := map[string][]byte{}
	for tr := tar.NewReader(gz); ; {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", logArchive, err)
		}
		b, err := io.ReadAll(io.LimitReader(tr, maxLog))
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", logArchive, h.Name, err)
		}
		logs[path.Clean(h.Name)] = b
	}
	return func(name string) ([]byte, error) {
		if b, ok := logs[path.Clean(name)]; ok {
			return b, nil
		}
		return nil, fmt.Errorf("%s has no %s: %w", logArchive, name, os.ErrNotExist)
	}, nil
}
