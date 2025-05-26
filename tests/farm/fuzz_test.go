package farm_test

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/farm"
)

// FuzzRead reads any text as a farm record. What it reads must check, advise and list its
// harvests without a panic, and a record written out must read back to the same bytes.
func FuzzRead(f *testing.F) {
	if data, err := os.ReadFile("../../examples/saltings.json"); err == nil {
		f.Add(string(data))
	}
	f.Add(`{"farm": "A", "areas": [{"name": "Bay", "class": "B", "trestles": 2, "per_trestle": 6}], "lots": [` +
		`{"id": "L1", "species": "pacific", "area": "Bay", "placed": "2025-01-01", "count": 100, "size_mm": 10, ` +
		`"events": [{"kind": "harvest", "on": "2025-06-01", "count": 100, "kg": 9}]}]}`)
	f.Add(`{"farm": "", "areas": [{"name": "Bay", "class": "D"}], "lots": [{"id": "L1", "placed": "2025-13-01"}]}`)
	f.Add(`{"farm": "A", "areas": [], "lots": [], "extra": 1}`)
	f.Fuzz(func(t *testing.T, text string) {
		rec, err := farm.Read(strings.NewReader(text))
		if err != nil {
			return
		}
		_ = farm.Check(rec)
		_ = farm.Advice(rec, time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC))
		_ = rec.Harvests(time.Time{}, time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC))
		for _, l := range rec.Lots {
			_ = l.On(time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC)).Survival(l.Count)
		}
		data, err := rec.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		back, err := farm.Read(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("a record written out does not read back: %v\n%s", err, data)
		}
		again, err := back.Marshal()
		if err != nil || !bytes.Equal(data, again) {
			t.Fatalf("a round trip changed the record:\n%s\n%s", data, again)
		}
	})
}
