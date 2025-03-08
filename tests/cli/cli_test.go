package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
	"github.com/craftbyte-dev/cultchworks/version"
)

func TestOverview(t *testing.T) {
	r := run()
	code(t, r, cli.Usage)
	if !strings.HasPrefix(r.err, "usage: cultchworks <command>") {
		t.Errorf("err %q", r.err)
	}
	for _, words := range [][]string{{"help"}, {"--help"}, {"-h"}} {
		r = run(words...)
		code(t, r, cli.OK)
		has(t, r, "convert", "cultchworks help <command>")
	}
}

func TestVersion(t *testing.T) {
	for _, w := range []string{"version", "--version"} {
		r := run(w)
		code(t, r, cli.OK)
		if r.out != "cultchworks "+version.Number+"\n" {
			t.Errorf("%q", r.out)
		}
	}
}

func TestAnUnknownCommand(t *testing.T) {
	r := run("shuck")
	code(t, r, cli.Usage)
	if !strings.Contains(r.err, `there is no "shuck" command`) {
		t.Errorf("%q", r.err)
	}
	r = run("help", "shuck")
	code(t, r, cli.Usage)
}

func TestHelpForEachCommand(t *testing.T) {
	for _, n := range cli.Commands() {
		r := run("help", n)
		code(t, r, cli.OK)
		has(t, r, "usage: cultchworks "+n, "example: cultchworks "+n)
		if !strings.HasPrefix(cli.Example(n), "cultchworks "+n+" ") {
			t.Errorf("%s: example %q", n, cli.Example(n))
		}
		r = run(n, "-h")
		code(t, r, cli.OK)
		has(t, r, "usage: ")
	}
}

func TestEveryCommandIsInASection(t *testing.T) {
	placed := map[string]int{}
	for _, names := range cli.Sections() {
		for _, n := range names {
			placed[n]++
		}
	}
	for _, n := range cli.Commands() {
		if placed[n] != 1 {
			t.Errorf("%s is in %d sections", n, placed[n])
		}
	}
	if strings.Contains(run("help").out, "\nother:") {
		t.Error("a command is in no section")
	}
}

func TestConvert(t *testing.T) {
	r := run("convert", "3", "fathoms", "--to", "m", "--kind", "length")
	code(t, r, cli.OK)
	if r.out != "3 fathoms is 5.4864 m.\n" {
		t.Errorf("%q", r.out)
	}
	r = run("convert", "--kind", "speed", "2 kn", "--to", "m/s")
	has(t, r, "2 kn is 1.0289 m/s.")
	r = run("convert", "--kind", "temperature")
	code(t, r, cli.OK)
	has(t, r, "temperature is read in C, F.")
}

func TestConvertRefusals(t *testing.T) {
	refused(t, run("convert", "3 m", "--to", "ft"), "--kind")
	refused(t, run("convert", "--kind", "depth"), "--kind")
	refused(t, run("convert", "--kind", "length", "--to", "ft"), "give the quantity")
	refused(t, run("convert", "--kind", "length", "3 m"), "--to")
	refused(t, run("convert", "--kind", "length", "3 kg", "--to", "ft"), "kg is not a unit of length")
	refused(t, run("convert", "--kind", "length", "3 m", "--to", "kn"), "--to")
	refused(t, run("convert", "--colour", "red"), "flag provided but not defined")
}
