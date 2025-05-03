package farm

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Marshal writes a record as the file keeps it: indented by two spaces, with a newline at
// the end, and no HTML escapes to make a name like "Mill & Sons" hard to read.
func (f Farm) Marshal() ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(f); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// Save writes a record over a file by way of a new file beside it, keeping the old file's
// permissions, so a record is never left half written.
func (f Farm) Save(path string) error {
	data, err := f.Marshal()
	if err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".record-*")
	if err != nil {
		return err
	}
	done := false
	defer func() {
		if !done {
			os.Remove(tmp.Name())
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), mode); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return err
	}
	done = true
	return nil
}

// Place adds a new lot.
func (f *Farm) Place(l Lot) error {
	if _, ok := f.Lot(l.ID); ok {
		return fmt.Errorf("there is a lot %s already", l.ID)
	}
	l.Events = nil
	f.Lots = append(f.Lots, l)
	return nil
}

// Add adds an event to the end of a lot's events.
func (f *Farm) Add(id string, e Event) error {
	for i := range f.Lots {
		if f.Lots[i].ID == id {
			f.Lots[i].Events = append(f.Lots[i].Events, e)
			return nil
		}
	}
	return fmt.Errorf("there is no lot %s", id)
}

// ErrNotClean is returned for a record that has problems before anything is added to it.
var ErrNotClean = errors.New("the record has problems already; lint it and put them right first")

// Change applies a change to a copy of a record and gives the copy, or the problems the
// change brings. The record must be clean to start with.
func (f Farm) Change(do func(*Farm) error) (Farm, []Problem, error) {
	if len(Check(f)) > 0 {
		return Farm{}, nil, ErrNotClean
	}
	data, err := json.Marshal(f)
	if err != nil {
		return Farm{}, nil, err
	}
	var c Farm
	if err := json.Unmarshal(data, &c); err != nil {
		return Farm{}, nil, err
	}
	if err := do(&c); err != nil {
		return Farm{}, nil, err
	}
	if ps := Check(c); len(ps) > 0 {
		return Farm{}, ps, nil
	}
	return c, nil, nil
}
