package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

func TestFeedLarvae(t *testing.T) {
	r := run("feed", "--tank", "2000L", "--day", "10", "--residual", "15", "--culture", "iso=8e6,chaet=12e6")
	code(t, r, cli.OK)
	has(t, r, "alga                    share  culture    cells to add  culture to add",
		"Isochrysis (T-Iso)      50%    8.0 m/mL   40.0 bn       5.0 l",
		"Chaetoceros calcitrans  50%    12.0 m/mL  76.0 bn       6.3 l",
		"Day 10 larvae in 2000 l: fed to 55 Isochrysis cells a microlitre, 15 left from the last feed.")
	// Young larvae are fed thinner; a share given leaves the rest to the other.
	r = run("feed", "--tank", "2000L", "--day", "2", "--culture", "iso=8e6@0.75,chaet=12e6")
	has(t, r, "Isochrysis (T-Iso)      75%    8.0 m/mL   30.0 bn       3.8 l",
		"Chaetoceros calcitrans  25%    12.0 m/mL  19.0 bn       1.6 l", "fed to 20 Isochrysis")
}

func TestFeedLarvaeFindings(t *testing.T) {
	// 27 l in 500 is thin enough; half the culture's strength is not.
	code(t, run("feed", "--tank", "500L", "--day", "22", "--culture", "tetra=2e5"), cli.OK)
	r := run("feed", "--tank", "500L", "--day", "22", "--culture", "tetra=1e5")
	code(t, r, cli.Findings)
	has(t, r, "Tetraselmis suecica  100%   0.1 m/mL  5.5 bn        54.6 l",
		"Check: 55 l of culture is over a tenth of the tank: thicker cultures or a water change.")
	r = run("feed", "--tank", "2000L", "--day", "10", "--residual", "80", "--culture", "iso=8e6")
	code(t, r, cli.Findings)
	has(t, r, "Isochrysis (T-Iso)  100%   8.0 m/mL  0.0 m         0.0 l",
		"Check: 80 cells a microlitre are left, over the 55 fed to: the larvae are not eating; check them.")
}

func TestFeedSpat(t *testing.T) {
	r := run("feed", "--spat", "5kg", "--culture", "tetra=1e6@0.6,muel=4e6", "--units", "us")
	code(t, r, cli.OK)
	has(t, r, "Tetraselmis suecica   60%    1.0 m/mL  300.0 bn      79.3 gal",
		"Chaetoceros muelleri  40%    4.0 m/mL  571.4 bn      37.7 gal",
		"11.0 lb of spat at 2.0% of their live weight a day: 0.22 lb of dry algae.")
	has(t, run("feed", "--spat", "5kg", "--share", "4", "--culture", "tetra=1e6"), "1000.0 l", "0.20 kg of dry algae")
}

func TestFeedJSON(t *testing.T) {
	var doc struct {
		Target float64 `json:"target_cells_ul"`
		Doses  []struct {
			Alga   string  `json:"alga"`
			Share  float64 `json:"share"`
			Litres float64 `json:"litres"`
		} `json:"doses"`
	}
	r := run("feed", "--tank", "2000L", "--day", "10", "--residual", "15", "--culture", "iso=8e6,muel=4e6,pav=6e6",
		"--format", "json")
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || doc.Target != 55 || len(doc.Doses) != 3 ||
		doc.Doses[1].Share != 0.3333 || doc.Doses[0].Litres != 3.33 {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestFeedRefusals(t *testing.T) {
	refused(t, run("feed", "--tank", "2000L", "--day", "4"), "give --culture")
	refused(t, run("feed", "--culture", "iso=8e6"), "one of them")
	refused(t, run("feed", "--culture", "iso=8e6", "--tank", "2000L", "--spat", "5kg"), "one of them")
	refused(t, run("feed", "--culture", "iso", "--tank", "2000L", "--day", "4"), "KEY=CELLS")
	refused(t, run("feed", "--culture", "kelp=8e6", "--tank", "2000L", "--day", "4"), "no alga")
	refused(t, run("feed", "--culture", "iso=8e6,iso=9e6", "--tank", "2000L", "--day", "4"), "given twice")
	refused(t, run("feed", "--culture", "iso=lots", "--tank", "2000L", "--day", "4"), "cells a millilitre")
	refused(t, run("feed", "--culture", "iso=8e12", "--tank", "2000L", "--day", "4"), "cells a millilitre")
	refused(t, run("feed", "--culture", "iso=8e6@2", "--tank", "2000L", "--day", "4"), "a share")
	refused(t, run("feed", "--culture", "iso=8e6@0.5", "--tank", "2000L", "--day", "4"), "come to 0.50, not 1")
	refused(t, run("feed", "--culture", "iso=8e6@0.7,pav=6e6@0.6", "--tank", "2000L", "--day", "4"), "come to 1.30")
	refused(t, run("feed", "--culture", "iso=8e6@1,pav=6e6", "--tank", "2000L", "--day", "4"), "leave nothing")
	refused(t, run("feed", "--culture", "iso=8e6", "--tank", "2000", "--day", "4"), "--tank")
	refused(t, run("feed", "--culture", "iso=8e6", "--tank", "2000L"), "--day")
	refused(t, run("feed", "--culture", "iso=8e6", "--tank", "2000L", "--day", "4", "--residual", "-1"), "--residual")
	refused(t, run("feed", "--culture", "iso=8e6", "--spat", "heavy"), "--spat")
	refused(t, run("feed", "--culture", "iso=8e6", "--spat", "5kg", "--share", "0"), "--share")
}
