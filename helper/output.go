package helper

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// StdoutOutputDir is the value of the output directory meaning that the
// export is written to standard output.
const StdoutOutputDir = "-"

// ErrFileExists is returned when an output file already exists. Existing
// files are never overwritten.
var ErrFileExists = errors.New("file exists")

// WriteNewFile writes the content produced by write into a new file at
// path. It fails with ErrFileExists if the file already exists (including
// one written earlier in the same run), and removes the file if write fails.
func WriteNewFile(path string, write func(io.Writer) error) (err error) {
	file, err := os.OpenFile(filepath.Clean(path), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%w: %s", ErrFileExists, path)
		}
		return fmt.Errorf("unable to create file %s: %w", path, err)
	}

	defer func() {
		closeErr := file.Close()
		if err == nil && closeErr != nil {
			err = fmt.Errorf("unable to close file %s: %w", path, closeErr)
		}
		if err != nil {
			_ = os.Remove(path)
		}
	}()

	if err = write(file); err != nil {
		return fmt.Errorf("unable to write file %s: %w", path, err)
	}
	return nil
}

// WriteOutput writes the content produced by write to standard output when
// outputDir is StdoutOutputDir, or else to a new file named fileName in
// outputDir.
func WriteOutput(outputDir, fileName string, stdout io.Writer, write func(io.Writer) error) (string, error) {
	if outputDir == StdoutOutputDir {
		return StdoutOutputDir, write(stdout)
	}
	path := filepath.Join(outputDir, fileName)
	return path, WriteNewFile(path, write)
}
