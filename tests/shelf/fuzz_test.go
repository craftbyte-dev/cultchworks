package shelf_test

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/craftbyte-dev/cultchworks/shelf"
	"github.com/craftbyte-dev/cultchworks/species"
)

// FuzzReadLog reads any text as a logger's file. The time out of bounds is never more
// than the time logged, and the life used is never less than nothing.
func FuzzReadLog(f *testing.F) {
	if data, err := os.ReadFile("../../examples/consignment.csv"); err == nil {
		f.Add(string(data))
	}
	f.Add("time,temp\n2025-03-10 06:00,14\n2025-03-10 07:00,1\n2025-03-10 08:00,11\n")
	f.Add("temp,time\n4,2025-03-10 06:00\n4,2025-03-10 05:00\n")
	f.Add("time,temp\n0000-01-10 0:00,10.1,0\n1000-01-10 0:00,10.1")
	f.Add("time,temp\n2024-01-01 00:00,30\n2025-01-01 00:00,30\n")
	f.Fuzz(func(t *testing.T, text string) {
		rs, err := shelf.ReadLog(strings.NewReader(text))
		if err != nil || len(rs) == 0 {
			return
		}
		end := rs[len(rs)-1].At.Add(time.Hour)
		under, over := shelf.Outside(rs, end, shelf.Coldest, shelf.Warmest)
		if span := end.Sub(rs[0].At).Hours(); under < 0 || over < 0 || under+over > span+1e-9 {
			t.Fatalf("%v under and %v over in %v h", under, over, span)
		}
		_, _ = shelf.Chilled(rs, shelf.Warmest)
		for _, s := range species.All() {
			if used := shelf.Used(s, rs, end); !(used >= 0) {
				t.Fatalf("%s used %v", s.Key, used)
			}
		}
	})
}
