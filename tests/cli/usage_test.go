package cli_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

var (
	optionLine = regexp.MustCompile(`(?m)^  (--[a-z][a-z-]*)`)
	usageFlag  = regexp.MustCompile(`--[a-z][a-z-]*`)
)

// optionsOf are the options help lists for a command, and the flags its usage names.
func optionsOf(t *testing.T, name string) (listed, named []string) {
	t.Helper()
	out := run("help", name).out
	at := strings.Index(out, "\noptions:\n")
	if at < 0 {
		t.Fatalf("help %s lists no options", name)
	}
	for _, m := range optionLine.FindAllStringSubmatch(out[at:], -1) {
		listed = append(listed, m[1])
	}
	for _, f := range usageFlag.FindAllString(usageOf(t, name), -1) {
		if !slices.Contains(named, f) {
			named = append(named, f)
		}
	}
	return listed, named
}

// The usage line names every option a command takes and no other, so it is the whole of
// what the command takes.
func TestEveryUsageNamesItsOptions(t *testing.T) {
	checked := 0
	for _, name := range cli.Commands() {
		out := run("help", name).out
		if !strings.Contains(out, "\noptions:\n") {
			continue
		}
		checked++
		listed, named := optionsOf(t, name)
		if len(listed) == 0 {
			t.Errorf("%s: no option read from its help", name)
		}
		for _, o := range listed {
			if !slices.Contains(named, o) {
				t.Errorf("%s takes %s, but its usage does not name it", name, o)
			}
		}
		for _, o := range named {
			if !slices.Contains(listed, o) {
				t.Errorf("%s names %s in its usage, but does not take it", name, o)
			}
		}
	}
	if checked < 30 {
		t.Errorf("only %d commands checked", checked)
	}
}

// A command with nothing a unit system changes refuses --units rather than pass over it.
func TestUnitsOnlyWhereTheyChangeSomething(t *testing.T) {
	for _, name := range []string{"toxins", "spat", "monitoring", "lint", "cost", "closure", "classify", "bloom"} {
		if strings.Contains(usageOf(t, name), "--units") {
			t.Errorf("%s offers --units", name)
		}
		r := run(name, "--units", "us")
		if r.code != cli.Usage || !strings.Contains(r.err, "-units") {
			t.Errorf("%s --units us: exit %d %q", name, r.code, r.err)
		}
	}
	for _, name := range []string{"sampling", "salinity", "water", "tide", "grow"} {
		if !strings.Contains(usageOf(t, name), "[--units U]") {
			t.Errorf("%s does not offer --units", name)
		}
	}
}
