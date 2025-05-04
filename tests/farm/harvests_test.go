package farm_test

import (
	"testing"
	"time"
)

func TestHarvests(t *testing.T) {
	f := example(t)
	all := f.Harvests(time.Time{}, time.Time{})
	if len(all) != 8 {
		t.Fatalf("%d", len(all))
	}
	for i := 1; i < len(all); i++ {
		if all[i].Day().Before(all[i-1].Day()) {
			t.Errorf("out of order at %d", i)
		}
	}
	// Both ends count.
	hs := f.Harvests(day("2024-11-05"), day("2024-12-10"))
	if len(hs) != 3 || hs[0].Lot.ID != "C23-06" || hs[0].Area != "Creek" || hs[0].Size != 76 || hs[2].Event.Count != 18000 {
		t.Errorf("%+v", hs)
	}
	if hs := f.Harvests(day("2025-03-01"), time.Time{}); len(hs) != 0 {
		t.Errorf("%+v", hs)
	}
}

func TestHarvestsFollowTheLotsMoves(t *testing.T) {
	f := good()
	hs := f.Harvests(time.Time{}, time.Time{})
	if len(hs) != 1 || hs[0].Area != "Creek" || hs[0].Size != 80 {
		t.Errorf("%+v", hs)
	}
}
