package grading_test

import (
	"os"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/grading"
	"github.com/craftbyte-dev/cultchworks/species"
)

// FuzzRead reads any text as a grading sheet and sums it for every species: the counts
// summed are the counts read.
func FuzzRead(f *testing.F) {
	if data, err := os.ReadFile("../../examples/b24-07-grading.csv"); err == nil {
		f.Add(string(data))
	}
	f.Add("date,batch,grade,count,kg\n2025-03-14,B,dead,40,0\n2025-03-14,B,back,1000,2.5\n")
	f.Add("kg,count,grade,batch,date\n1e400,-1,1,B,2025-03-14\n")
	f.Fuzz(func(t *testing.T, text string) {
		lots, err := grading.Read(strings.NewReader(text))
		if err != nil {
			return
		}
		read := 0
		for _, l := range lots {
			read += l.Count
		}
		for _, s := range species.All() {
			summed := 0
			for _, tot := range grading.Sum(lots, s) {
				summed += tot.Count
				_ = tot.Mean()
			}
			if summed != read {
				t.Fatalf("%s: %d summed of %d read", s.Key, summed, read)
			}
		}
	})
}
