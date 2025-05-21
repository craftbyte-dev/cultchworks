package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/bloom"
	"github.com/craftbyte-dev/cultchworks/classify"
	"github.com/craftbyte-dev/cultchworks/cli"
	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/toxins"
	"github.com/craftbyte-dev/cultchworks/units"
)

func TestExplainListsTheTopics(t *testing.T) {
	names := cli.Topics()
	if len(names) != 6 {
		t.Fatalf("%v", names)
	}
	r := run("explain")
	code(t, r, cli.OK)
	for _, n := range names {
		if !strings.Contains(r.out, "\n  "+n+" ") {
			t.Errorf("the list lacks %s:\n%s", n, r.out)
		}
	}
	var doc map[string]string
	r = run("explain", "--format", "json")
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || len(doc) != len(names) {
		t.Errorf("%v %v", err, doc)
	}
}

// The figures come from the tables the checks use, so a change to a limit shows here.
func TestExplainReadsTheTables(t *testing.T) {
	r := run("explain", "classes")
	code(t, r, cli.OK)
	for _, c := range classify.Classes {
		has(t, r, "\n  "+c.Name+" ", units.Number(c.Limit, 0), c.Treatment)
	}
	has(t, r, "  A      230                  80%    700 ", "An area meeting no class is prohibited: no harvest.")

	r = run("explain", "toxins")
	for _, x := range toxins.Toxins {
		has(t, r, x.Name, x.About, units.Number(x.Limit, 0)+" "+x.Unit)
	}
	has(t, r, "on the second clear result in a row")

	r = run("explain", "bloom")
	for _, g := range bloom.Genera {
		has(t, r, g.Name, units.Number(g.Trigger, 0)+" cells/l")
	}

	r = run("explain", "PURIFYING")
	code(t, r, cli.OK)
	for _, s := range species.All() {
		has(t, r, s.Name)
	}
	has(t, r, "  blue mussel     5 C             19.0               70 kg/m2",
		"at least 42 hours, in water no warmer than 20 C", "at least 3.0 l/kg of water", "once an hour")
}

func TestExplainWorksTheFigures(t *testing.T) {
	has(t, run("explain", "keeping"), "  Pacific oyster  12.0         14.4         6.9",
		"used 2.5 times faster for each 10 C warmer", "between 2 C and 10 C")
	has(t, run("explain", "oxygen"), "  mussel  10.6 mg/kg/h  15.0 mg/kg/h  21.2 mg/kg/h")
	// In US units a load is in pounds a square foot, a warming in Fahrenheit degrees.
	has(t, run("explain", "purifying", "--units", "us"),
		"  blue mussel     41 F            19.0               14 lb/ft2", "no warmer than 68 F", "0.4 gal/lb")
	has(t, run("explain", "oxygen", "--units", "us"), "  oyster  2.6 mg/lb/h  3.6 mg/lb/h  5.1 mg/lb/h",
		"for each 18 F warmer")
	has(t, run("explain", "keeping", "--units", "us"), "days at 39 F  days at 36 F  days at 50 F")
}

func TestExplainJSONKeysTheColumns(t *testing.T) {
	r := run("explain", "classes", "--format", "json")
	code(t, r, cli.OK)
	var doc struct {
		Topic string
		Rows  []map[string]string
		Rules []string
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Topic != "classes" || len(doc.Rows) != len(classify.Classes) || len(doc.Rules) != 2 {
		t.Fatalf("%+v", doc)
	}
	if doc.Rows[1]["class"] != "B" || doc.Rows[1]["none over"] != "46000" || doc.Rows[1]["share"] != "90%" {
		t.Errorf("%v", doc.Rows[1])
	}
}

func TestExplainEveryTopicInEveryForm(t *testing.T) {
	for _, n := range cli.Topics() {
		for _, f := range []string{"text", "csv", "markdown", "json"} {
			for _, u := range []string{"metric", "us"} {
				r := run("explain", n, "--format", f, "--units", u)
				if r.code != cli.OK || strings.TrimSpace(r.out) == "" {
					t.Errorf("%s %s %s: %d %q", n, f, u, r.code, r.err)
				}
			}
		}
	}
}

func TestExplainRefuses(t *testing.T) {
	refused(t, run("explain", "tides"), `no topic "tides": bloom, classes`)
	refused(t, run("explain", "classes", "toxins"), "give one topic, not 2")
	refused(t, run("explain", "classes", "--format", "xml"), "--format")
}
