package cli_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

func script(t *testing.T, shell string) string {
	t.Helper()
	r := run("completion", shell)
	code(t, r, cli.OK)
	return r.out
}

func TestCompletionNamesEveryCommand(t *testing.T) {
	bash, zsh, fish := script(t, "bash"), script(t, "zsh"), script(t, "fish")
	for _, n := range append(cli.Commands(), "help", "version") {
		if !strings.Contains(bash, "\n    "+n+") opts=") {
			t.Errorf("bash lacks %s", n)
		}
		if !strings.Contains(zsh, "\n    '"+n+":") {
			t.Errorf("zsh lacks %s", n)
		}
		if !strings.Contains(fish, " -a "+n+" -d ") {
			t.Errorf("fish lacks %s", n)
		}
	}
}

func TestCompletionKnowsTheOptionsAndValues(t *testing.T) {
	has(t, run("completion", "bash"),
		`    keep) opts="--format --harvested --now --species --temp --units"; words="" ;;`,
		`    record) opts=`, `words="place grade move loss harvest" ;;`,
		`    --units) COMPREPLY=($(compgen -W "metric us" -- "$cur")); return ;;`,
		`    --anchor) COMPREPLY=($(compgen -W "block embedment" -- "$cur")); return ;;`)
	// A free value completes nothing, a file option files, a short list its values.
	has(t, run("completion", "zsh"), `'--now[the time to give the life left at]:now: ' \`,
		`'--log[a sea temperature log, for the forecast]:log:_files' \`,
		`'--species[the shellfish kept]:species:(eastern manila mussel native pacific)' \`,
		`'1:word:(bloom classes keeping oxygen purifying toxins)' \`)
	has(t, run("completion", "fish"),
		`complete -c cultchworks -n '__fish_seen_subcommand_from keep' -l now -d 'the time to give the life left at' -x`,
		`-l out -d 'write the schema to a new file instead of here' -r -F`,
		`-l kind -d 'the kind of quantity: length, mass, temperature, duration, volume, flow, speed or area' -xa 'length mass`)
}

// The text a shell reads as syntax is escaped: zsh's brackets, colons and quotes, fish's
// quotes.
func TestCompletionEscapes(t *testing.T) {
	has(t, run("completion", "zsh"), `'chain:follow a consignment'\''s temperature logger\: how soon`,
		`'--anchor[the kind of anchor\: block or embedment]:anchor:(block embedment)' \`)
	has(t, run("completion", "fish"), `-d 'the oxygen water holds at its temperature and salt, a reading\'s share of it`)
}

func TestCompletionRefuses(t *testing.T) {
	refused(t, run("completion"), "give one shell: bash, fish, zsh")
	refused(t, run("completion", "bash", "zsh"), "give one shell")
	refused(t, run("completion", "tcsh"), `no completion for "tcsh"`)
}

// complete runs the bash script as bash would on a line, and gives what it offers.
func complete(t *testing.T, path, line string) string {
	t.Helper()
	prog := `source "$1"; read -ra COMP_WORDS <<< "$2"; [[ "$2" == *" " ]] && COMP_WORDS+=("")
COMP_CWORD=$((${#COMP_WORDS[@]}-1)); _cultchworks; echo "${COMPREPLY[*]}"`
	out, err := exec.Command("bash", "-c", prog, "_", path, line).CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v\n%s", line, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestBashCompletes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("bash on Windows runners may be another system's")
	}
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("no bash")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "cultchworks.bash")
	if err := os.WriteFile(path, []byte(script(t, "bash")), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "season.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if wd, err := os.Getwd(); err == nil {
		t.Cleanup(func() { _ = os.Chdir(wd) })
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	for line, want := range map[string]string{
		"cultchworks ex":                         "explain",
		"cultchworks explain ":                   "bloom classes keeping oxygen purifying toxins",
		"cultchworks explain classes --u":        "--units",
		"cultchworks keep --species p":           "pacific",
		"cultchworks record ":                    "place grade move loss harvest",
		"cultchworks convert 3 fathoms --kind v": "volume",
		"cultchworks help sal":                   "salinity",
		"cultchworks help sam":                   "sampling",
		"cultchworks lint sea":                   "season.json",
		"cultchworks mooring --anchor e":         "embedment",
	} {
		if got := complete(t, path, line); got != want {
			t.Errorf("%q gave %q, not %q", line, got, want)
		}
	}
}

// Each script parses in its own shell, where the shell is on hand.
func TestCompletionParses(t *testing.T) {
	checks := map[string][]string{"bash": {"bash", "-n"}, "zsh": {"zsh", "-n"}, "fish": {"fish", "--no-execute"}}
	ran := 0
	for _, shell := range cli.Shells {
		c := checks[shell]
		if _, err := exec.LookPath(c[0]); err != nil || runtime.GOOS == "windows" {
			continue
		}
		path := filepath.Join(t.TempDir(), "completion."+shell)
		if err := os.WriteFile(path, []byte(script(t, shell)), 0o644); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(c[0], append(c[1:], path)...).CombinedOutput(); err != nil {
			t.Errorf("%s: %v\n%s", shell, err, out)
		}
		ran++
	}
	if ran == 0 {
		t.Skip("no shell to check with")
	}
}
