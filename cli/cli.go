// Package cli is the cultchworks command line: one command a job, each reading its
// options and files, writing a table with notes under it, and leaving an exit code that
// says whether everything was in order.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"

	"github.com/craftbyte-dev/cultchworks/version"
)

// Exit codes.
const (
	OK       = 0 // all in order
	Failed   = 1 // a file could not be read or written
	Usage    = 2 // the command line could not be used
	Findings = 3 // the results hold something to check
)

// call is one run of a command: its words and the streams it reads and writes.
type call struct {
	name     string
	args     []string
	in       io.Reader
	out, err io.Writer
}

// command is one job the program does.
type command struct {
	about   string // one line for the overview
	usage   string
	example string // a line that runs, shown by help and run by the tests
	run     func(c *call) error
}

var commands = map[string]command{}

func register(name string, c command) {
	if _, dup := commands[name]; dup {
		panic("two commands named " + name)
	}
	commands[name] = c
}

// usageError is a command line that cannot be used.
type usageError string

func (u usageError) Error() string { return string(u) }

func usagef(format string, a ...any) error { return usageError(fmt.Sprintf(format, a...)) }

// errFindings ends a command whose results hold something to check.
var errFindings = errors.New("findings")

// Run runs a command line and returns its exit code.
func Run(argv []string, in io.Reader, out, errOut io.Writer) int {
	if len(argv) == 0 {
		fmt.Fprint(errOut, overview())
		return Usage
	}
	switch argv[0] {
	case "version", "--version":
		fmt.Fprintf(out, "cultchworks %s\n", version.Number)
		return OK
	case "help", "-h", "--help":
		return help(out, errOut, argv[1:])
	}
	cmd, ok := commands[argv[0]]
	if !ok {
		fmt.Fprintf(errOut, "cultchworks: there is no %q command\n\n%s", argv[0], overview())
		return Usage
	}
	c := &call{name: argv[0], args: argv[1:], in: in, out: out, err: errOut}
	err := cmd.run(c)
	var ue usageError
	switch {
	case err == nil:
		return OK
	case errors.Is(err, errFindings):
		return Findings
	case errors.Is(err, flag.ErrHelp):
		fmt.Fprintf(out, "usage: %s\n", cmd.usage)
		return OK
	case errors.As(err, &ue):
		fmt.Fprintf(errOut, "cultchworks %s: %s\nusage: %s\n", c.name, err, cmd.usage)
		return Usage
	}
	fmt.Fprintf(errOut, "cultchworks %s: %s\n", c.name, err)
	return Failed
}

// Commands lists the commands by name.
func Commands() []string {
	out := make([]string, 0, len(commands))
	for n := range commands {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Example is a command's example line.
func Example(name string) string { return commands[name].example }

// sections groups the commands in the overview by the part of the farm they serve. A
// command in no section is listed under "other", and a test holds that list empty.
var sections = []struct {
	title string
	names []string
}{
	{"the stock", []string{"species", "grow", "grade", "stock", "spawning"}},
	{"hatchery", []string{"feed", "spat"}},
	{"the gear", []string{"longline", "mooring", "crew"}},
	{"the water", []string{"water", "compare", "tide", "windows", "salinity", "oxygen"}},
	{"food safety", []string{"classify", "closure", "toxins", "bloom", "sampling", "monitoring", "relay"}},
	{"after harvest", []string{"depurate", "cycle", "keep", "chain"}},
	{"the farm record", []string{"new", "info", "lint", "record", "trace", "inventory", "plan", "cost", "report", "schema"}},
	{"help", []string{"explain", "convert", "completion"}},
}

// Sections is each section's title and commands, for the tests and the README.
func Sections() map[string][]string {
	out := map[string][]string{}
	for _, s := range sections {
		out[s.title] = append([]string(nil), s.names...)
	}
	return out
}

func overview() string {
	var b strings.Builder
	b.WriteString("usage: cultchworks <command> [options] [files]\n")
	placed := map[string]bool{}
	list := func(title string, names []string) {
		fmt.Fprintf(&b, "\n%s:\n", title)
		for _, n := range names {
			if c, ok := commands[n]; ok {
				fmt.Fprintf(&b, "  %-12s %s\n", n, c.about)
				placed[n] = true
			}
		}
	}
	for _, s := range sections {
		list(s.title, s.names)
	}
	var rest []string
	for _, n := range Commands() {
		if !placed[n] {
			rest = append(rest, n)
		}
	}
	if len(rest) > 0 {
		list("other", rest)
	}
	b.WriteString("\ncultchworks help <command> gives a command's options and an example.\n")
	return b.String()
}

func help(out, errOut io.Writer, rest []string) int {
	if len(rest) == 0 {
		fmt.Fprint(out, overview())
		return OK
	}
	cmd, ok := commands[rest[0]]
	if !ok {
		fmt.Fprintf(errOut, "cultchworks help: there is no %q command\n", rest[0])
		return Usage
	}
	fmt.Fprintf(out, "%s\n\nusage: %s\nexample: %s\n", cmd.about, cmd.usage, cmd.example)
	if opts := optionsOf(rest[0]); len(opts) > 0 {
		fmt.Fprint(out, "\noptions:\n")
		for _, f := range opts {
			name := "--" + f.Name
			if f.DefValue != "" && f.DefValue != "false" {
				name += "=" + f.DefValue
			}
			fmt.Fprintf(out, "  %-22s %s\n", name, f.Usage)
		}
	}
	return OK
}

// sets keeps the flag set each command made last, so help can list its options.
var sets = struct {
	sync.Mutex
	m map[string]*flag.FlagSet
}{m: map[string]*flag.FlagSet{}}

// options makes the call's flag set, quiet, so its errors come back as usage errors.
func (c *call) options() *flag.FlagSet {
	fs := flag.NewFlagSet(c.name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	sets.Lock()
	sets.m[c.name] = fs
	sets.Unlock()
	return fs
}

// optionsOf runs a command asking for help, which defines its options and stops there.
func optionsOf(name string) []*flag.Flag {
	c := &call{name: name, args: []string{"-h"}, in: strings.NewReader(""), out: io.Discard, err: io.Discard}
	_ = commands[name].run(c)
	sets.Lock()
	fs := sets.m[name]
	sets.Unlock()
	var out []*flag.Flag
	if fs != nil {
		fs.VisitAll(func(f *flag.Flag) { out = append(out, f) })
	}
	return out
}

// parse reads the options wherever they come among the words, and returns the words.
func (c *call) parse(fs *flag.FlagSet) ([]string, error) {
	var words []string
	args := c.args
	for {
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil, err
			}
			return nil, usagef("%v", err)
		}
		args = fs.Args()
		if len(args) == 0 {
			return words, nil
		}
		words = append(words, args[0])
		args = args[1:]
	}
}

// parseNone reads the options of a command that takes no words.
func (c *call) parseNone(fs *flag.FlagSet) error {
	words, err := c.parse(fs)
	if err == nil && len(words) > 0 {
		return usagef("%s takes no file or word, but was given %s", c.name, strings.Join(words, " "))
	}
	return err
}
