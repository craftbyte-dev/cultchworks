package cli

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"strings"
	"text/tabwriter"

	"github.com/craftbyte-dev/cultchworks/units"
)

// Formats a command can write.
const (
	text     = "text"
	csvForm  = "csv"
	mdForm   = "markdown"
	jsonForm = "json"
)

// form is how a call writes its results: the format and the units.
type form struct {
	format, system *string
	units          units.System
}

// formFlags adds --format and --units.
func formFlags(fs *flag.FlagSet) *form {
	return &form{
		format: fs.String("format", text, "write text, csv, markdown or json"),
		system: fs.String("units", "metric", "write metric or us units"),
	}
}

// formatFlag adds --format alone, for a command with nothing a unit system changes: its
// units are metric and --units is refused, not passed over.
func formatFlag(fs *flag.FlagSet) *form {
	metric := "metric"
	return &form{format: fs.String("format", text, "write text, csv, markdown or json"), system: &metric}
}

// ready checks the format and reads the units.
func (f *form) ready() error {
	switch *f.format {
	case text, csvForm, mdForm, jsonForm:
	default:
		return usagef("--format: write text, csv, markdown or json, not %q", *f.format)
	}
	s, err := units.SystemNamed(*f.system)
	if err != nil {
		return usagef("--units: %v", err)
	}
	f.units = s
	return nil
}

func (f *form) json() bool { return *f.format == jsonForm }

// unitsFlag adds --units alone, for a command whose output has one form, and gives the
// reader of it to call once the flags are parsed.
func unitsFlag(fs *flag.FlagSet) func() (units.System, error) {
	name := fs.String("units", "metric", "write metric or us units")
	return func() (units.System, error) {
		s, err := units.SystemNamed(*name)
		if err != nil {
			return units.System{}, usagef("--units: %v", err)
		}
		return s, nil
	}
}

// table is a command's results: rows under a header and lines of notes after them.
type table struct {
	columns []string
	rows    [][]string
	lines   []string
}

func (t *table) add(cells ...string) { t.rows = append(t.rows, cells) }

func (t *table) say(format string, a ...any) { t.lines = append(t.lines, fmt.Sprintf(format, a...)) }

// check adds a finding: a note starting "Check:" that sets the exit code.
func (t *table) check(format string, a ...any) { t.say("Check: "+format+".", a...) }

// checks counts the findings.
func (t *table) checks() int {
	n := 0
	for _, l := range t.lines {
		if strings.HasPrefix(l, "Check: ") {
			n++
		}
	}
	return n
}

// show writes a table in the call's format; json is written with emit instead. It ends
// in errFindings when the table holds a finding.
func (f *form) show(w io.Writer, t table) error {
	switch *f.format {
	case csvForm:
		cw := csv.NewWriter(w)
		if err := cw.Write(t.columns); err != nil {
			return err
		}
		if err := cw.WriteAll(t.rows); err != nil {
			return err
		}
	case mdForm:
		cells := func(c []string) string {
			esc := make([]string, len(c))
			for i, s := range c {
				esc[i] = strings.ReplaceAll(s, "|", `\|`)
			}
			return "| " + strings.Join(esc, " | ") + " |\n"
		}
		fmt.Fprint(w, cells(t.columns))
		fmt.Fprintf(w, "|%s\n", strings.Repeat("---|", len(t.columns)))
		for _, r := range t.rows {
			fmt.Fprint(w, cells(r))
		}
		writeLines(w, t.lines, true)
	default:
		if len(t.columns) > 0 {
			tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
			fmt.Fprintln(tw, "  "+strings.Join(t.columns, "\t"))
			for _, r := range t.rows {
				fmt.Fprintln(tw, "  "+strings.Join(r, "\t"))
			}
			if err := tw.Flush(); err != nil {
				return err
			}
		}
		writeLines(w, t.lines, len(t.columns) > 0)
	}
	if t.checks() > 0 {
		return errFindings
	}
	return nil
}

func writeLines(w io.Writer, lines []string, gap bool) {
	if len(lines) == 0 {
		return
	}
	if gap {
		fmt.Fprintln(w)
	}
	for _, l := range lines {
		fmt.Fprintln(w, l)
	}
}

// emit writes a document as indented JSON, ending in errFindings when findings is not
// empty.
func emit(w io.Writer, doc any, findings []string) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return err
	}
	if len(findings) > 0 {
		return errFindings
	}
	return nil
}

// fixed rounds a figure for JSON, and writes -0 as 0.
func fixed(v float64, decimals int) float64 {
	p := math.Pow(10, float64(decimals))
	r := math.Round(v*p) / p
	if r == 0 {
		return 0
	}
	return r
}

func num(v float64, decimals int) string { return units.Number(v, decimals) }

func pct(share float64, decimals int) string { return units.Number(share*100, decimals) + "%" }

// count writes a whole number of things with its noun, adding an s past one.
func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
