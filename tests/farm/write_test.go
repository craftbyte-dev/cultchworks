package farm_test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/farm"
)

func TestMarshalRoundTrips(t *testing.T) {
	want, err := os.ReadFile("../../examples/saltings.json")
	if err != nil {
		t.Fatal(err)
	}
	got, err := example(t).Marshal()
	if err != nil || string(got) != string(want) {
		t.Errorf("the example does not come back as it was: %v", err)
	}
	b, _ := farm.Farm{Name: "Mill & Sons <Bay>"}.Marshal()
	if !strings.Contains(string(b), `"Mill & Sons <Bay>"`) {
		t.Errorf("%s", b)
	}
}

func TestSave(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "farm.json")
	if err := os.WriteFile(p, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := example(t).Save(p); err != nil {
		t.Fatal(err)
	}
	fh, _ := os.Open(p)
	f, err := farm.Read(fh)
	fh.Close()
	if err != nil || len(f.Lots) != 8 {
		t.Fatalf("%v %d", err, len(f.Lots))
	}
	if runtime.GOOS != "windows" {
		if st, _ := os.Stat(p); st.Mode().Perm() != 0o600 {
			t.Errorf("the record's permissions became %v", st.Mode().Perm())
		}
	}
	// Nothing is left beside it.
	if es, _ := os.ReadDir(dir); len(es) != 1 {
		t.Errorf("%d files", len(es))
	}
	if err := example(t).Save(filepath.Join(dir, "no", "such", "dir.json")); err == nil {
		t.Error("saved into a folder that is not there")
	}
}

func TestChange(t *testing.T) {
	f := good()
	next, ps, err := f.Change(func(c *farm.Farm) error {
		return c.Add("L1", farm.Event{On: "2024-12-01", Kind: farm.Loss, Count: 10})
	})
	if err != nil || len(ps) != 0 || len(next.Lots[0].Events) != 4 {
		t.Fatalf("%v %v", err, ps)
	}
	// The record changed from is left alone.
	if len(f.Lots[0].Events) != 3 {
		t.Error("the change reached the original")
	}
	_, ps, err = f.Change(func(c *farm.Farm) error {
		return c.Add("L1", farm.Event{On: "2024-12-01", Kind: farm.Loss, Count: 1000})
	})
	if err != nil || len(ps) != 1 || !strings.Contains(ps[0].What, "a loss takes 1 to the 800 alive") {
		t.Errorf("%v %v", err, ps)
	}
	if _, _, err := f.Change(func(c *farm.Farm) error { return c.Add("L9", farm.Event{}) }); err == nil ||
		err.Error() != "there is no lot L9" {
		t.Errorf("%v", err)
	}
	if _, _, err := f.Change(func(c *farm.Farm) error { return c.Place(farm.Lot{ID: "L1"}) }); err == nil ||
		err.Error() != "there is a lot L1 already" {
		t.Errorf("%v", err)
	}
	bad := good()
	bad.Name = ""
	if _, _, err := bad.Change(func(*farm.Farm) error { return nil }); !errors.Is(err, farm.ErrNotClean) {
		t.Errorf("%v", err)
	}
}

func TestPlaceDropsEvents(t *testing.T) {
	f := good()
	if err := f.Place(farm.Lot{ID: "L2", Events: []farm.Event{{Kind: farm.Loss}}}); err != nil {
		t.Fatal(err)
	}
	if l, _ := f.Lot("L2"); len(l.Events) != 0 {
		t.Errorf("%+v", l)
	}
}
