package cli

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
)

// bom is the byte order mark a spreadsheet writes at the head of a UTF-8 file.
var bom = []byte{0xEF, 0xBB, 0xBF}

// withoutBOM reads a file past a byte order mark at its head, so a sheet saved from a
// spreadsheet as UTF-8 reads like any other.
func withoutBOM(r io.Reader) io.Reader {
	br := bufio.NewReader(r)
	if head, err := br.Peek(len(bom)); err == nil && bytes.Equal(head, bom) {
		_, _ = br.Discard(len(bom))
	}
	return br
}

// readFile opens a file and reads it with one of the packages' readers, naming the file
// in what goes wrong.
func readFile[T any](path string, read func(io.Reader) (T, error)) (T, error) {
	fh, err := os.Open(path)
	if err != nil {
		var zero T
		return zero, err
	}
	defer fh.Close()
	v, err := read(withoutBOM(fh))
	if err != nil {
		var zero T
		return zero, fmt.Errorf("%s: %w", path, err)
	}
	return v, nil
}
