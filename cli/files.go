package cli

import (
	"fmt"
	"io"
	"os"
)

// readFile opens a file and reads it with one of the packages' readers, naming the file
// in what goes wrong.
func readFile[T any](path string, read func(io.Reader) (T, error)) (T, error) {
	fh, err := os.Open(path)
	if err != nil {
		var zero T
		return zero, err
	}
	defer fh.Close()
	v, err := read(fh)
	if err != nil {
		var zero T
		return zero, fmt.Errorf("%s: %w", path, err)
	}
	return v, nil
}
