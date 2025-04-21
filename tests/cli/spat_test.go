package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

func TestSpatForward(t *testing.T) {
	r := run("spat", "--eyed", "2e6", "--bags", "240", "--set", "30", "--loss", "1", "--days", "56")
	code(t, r, cli.OK)
	has(t, r, "day  spat alive  of the set", "0    600000      100%", "28   452832      75%", "56   341761      57%",
		"2000000 eyed larvae set 600000 spat, 10.0 a shell on 240 bags; half are lost in 69 days.")
	// A run that ends between weeks still shows its last day.
	r = run("spat", "--eyed", "2e6", "--bags", "240", "--set", "30", "--loss", "0", "--days", "10")
	code(t, r, cli.OK)
	has(t, r, "10   600000      100%", "none are lost.")
}

func TestSpatSetting(t *testing.T) {
	r := run("spat", "--eyed", "2e6", "--bags", "40", "--set", "30")
	code(t, r, cli.Findings)
	has(t, r, "Check: 60.0 spat a shell is crowded: add cultch, about 240 bags at 10 a shell.")
	r = run("spat", "--eyed", "2e5", "--bags", "40", "--set", "10")
	code(t, r, cli.Findings)
	has(t, r, "Check: 2.0 spat a shell wastes cultch: fewer bags or more larvae.")
	// Exactly crowded and exactly thin are both fine.
	code(t, run("spat", "--eyed", "2e6", "--bags", "120", "--set", "30"), cli.OK)
	code(t, run("spat", "--eyed", "3e5", "--bags", "100", "--set", "25"), cli.OK)
}

func TestSpatTarget(t *testing.T) {
	r := run("spat", "--target", "400000", "--set", "30", "--loss", "1", "--days", "56")
	code(t, r, cli.OK)
	has(t, r, "eyed larvae to buy  2340820", "spat that set       702246", "bags of cultch      281 at 10 spat a shell",
		"For 400000 spat alive 56 days after setting, 30% of the larvae setting and 1.0% of the spat lost a day.")
	has(t, run("spat", "--target", "400000", "--set", "30", "--loss", "1", "--days", "56", "--per-shell", "5"),
		"562 at 5 spat a shell")
}

func TestSpatJSON(t *testing.T) {
	var fwd struct {
		Set   float64 `json:"set"`
		Alive float64 `json:"alive"`
		Weeks []struct {
			Day int `json:"day"`
		} `json:"weeks"`
	}
	r := run("spat", "--eyed", "2e6", "--bags", "240", "--set", "30", "--format", "json")
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &fwd); err != nil || fwd.Set != 600000 || len(fwd.Weeks) != 9 ||
		fwd.Weeks[8].Day != 56 || fwd.Alive != 341761 {
		t.Errorf("%v %+v", err, fwd)
	}
	var back struct {
		Eyed float64 `json:"eyed"`
		Bags float64 `json:"bags"`
	}
	r = run("spat", "--target", "400000", "--set", "30", "--format", "json")
	if err := json.Unmarshal([]byte(r.out), &back); err != nil || back.Eyed != 2340820 || back.Bags != 281 {
		t.Errorf("%v %+v", err, back)
	}
}

func TestSpatRefusals(t *testing.T) {
	refused(t, run("spat"), "one of them")
	refused(t, run("spat", "--eyed", "2e6", "--target", "4e5"), "one of them")
	refused(t, run("spat", "--target", "4e5", "--bags", "40"), "without --bags")
	refused(t, run("spat", "--eyed", "2e6"), "--bags")
	refused(t, run("spat", "--eyed", "1e12", "--bags", "40"), "--eyed")
	refused(t, run("spat", "--eyed", "2e6", "--bags", "40", "--set", "0"), "--set")
	refused(t, run("spat", "--eyed", "2e6", "--bags", "40", "--loss", "60"), "--loss")
	refused(t, run("spat", "--eyed", "2e6", "--bags", "40", "--days", "-1"), "--days")
	refused(t, run("spat", "--eyed", "2e6", "--bags", "40", "--per-bag", "0"), "--per-bag")
	refused(t, run("spat", "--target", "4e5", "--per-shell", "0"), "--per-shell")
}
