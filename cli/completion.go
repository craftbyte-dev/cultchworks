package cli

import (
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/craftbyte-dev/cultchworks/species"
	"github.com/craftbyte-dev/cultchworks/units"
)

func init() {
	register("completion", command{
		about:   "write the script that completes commands, options and their values in bash, zsh or fish",
		usage:   "cultchworks completion SHELL",
		example: "cultchworks completion bash",
		run:     completionCommand,
	})
}

// Shells lists the shells a completion script is written for.
var Shells = []string{"bash", "fish", "zsh"}

// spec is what completes after one command: its options, the values some take, and the
// words it reads before any file.
type spec struct {
	name, about string
	options     []option
	words       []string
}

type option struct {
	name, usage string
	takes       bool     // false for a switch
	values      []string // the values it may take, where there are few
	file        bool     // it takes a file's name
}

// fileOptions are the options that name a file to read or write.
var fileOptions = map[string]bool{"log": true, "out": true, "rain": true, "site": true, "toxins": true}

// valuesOf gives the values an option may take where they are a short fixed list.
func valuesOf(name string) []string {
	switch name {
	case "format":
		return []string{text, csvForm, mdForm, jsonForm}
	case "units":
		return []string{units.Metric.Name, units.US.Name}
	case "anchor":
		return []string{"block", "embedment"}
	case "species":
		return species.Keys()
	case "kind":
		var out []string
		for k := units.Length; k <= units.Area; k++ {
			out = append(out, k.String())
		}
		return out
	}
	return nil
}

// wordsOf gives the words a command reads before its files, where they are a fixed list.
func wordsOf(name string) []string {
	switch name {
	case "help":
		return Commands()
	case "explain":
		return Topics()
	case "record":
		return []string{"place", "grade", "move", "loss", "harvest"}
	case "species":
		return species.Keys()
	case "completion":
		return Shells
	}
	return nil
}

// specs gathers every command's options, in name order.
func specs() []spec {
	var out []spec
	for _, n := range Commands() {
		s := spec{name: n, about: commands[n].about, words: wordsOf(n)}
		for _, f := range optionsOf(n) {
			b, ok := f.Value.(interface{ IsBoolFlag() bool })
			o := option{name: f.Name, usage: f.Usage, takes: !(ok && b.IsBoolFlag()), values: valuesOf(f.Name),
				file: fileOptions[f.Name]}
			s.options = append(s.options, o)
		}
		sort.Slice(s.options, func(i, j int) bool { return s.options[i].name < s.options[j].name })
		out = append(out, s)
	}
	// help and version are answered before any command runs, so they are not registered.
	out = append(out, spec{name: "help", about: "give the commands, or one command's options and an example",
		words: wordsOf("help")}, spec{name: "version", about: "give the version"})
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}

func completionCommand(c *call) error {
	fs := c.options()
	words, err := c.parse(fs)
	if err != nil {
		return err
	}
	if len(words) != 1 {
		return usagef("give one shell: %s", strings.Join(Shells, ", "))
	}
	switch words[0] {
	case "bash":
		writeBash(c.out, specs())
	case "zsh":
		writeZsh(c.out, specs())
	case "fish":
		writeFish(c.out, specs())
	default:
		return usagef("no completion for %q: %s", words[0], strings.Join(Shells, ", "))
	}
	return nil
}

func writeBash(w io.Writer, all []spec) {
	names := make([]string, len(all))
	for i, s := range all {
		names[i] = s.name
	}
	fmt.Fprint(w, "# bash completion for cultchworks: source it, or put it in bash_completion.d\n")
	fmt.Fprint(w, "_cultchworks() {\n")
	fmt.Fprint(w, "  local cur=\"${COMP_WORDS[COMP_CWORD]}\" prev=\"${COMP_WORDS[COMP_CWORD-1]}\"\n")
	fmt.Fprintf(w, "  if [ \"$COMP_CWORD\" -eq 1 ]; then\n    COMPREPLY=($(compgen -W %q -- \"$cur\"))\n    return\n  fi\n",
		strings.Join(names, " "))
	fmt.Fprint(w, "  local opts=\"\" words=\"\"\n  case \"${COMP_WORDS[1]}\" in\n")
	for _, s := range all {
		var opts []string
		for _, o := range s.options {
			opts = append(opts, "--"+o.name)
		}
		fmt.Fprintf(w, "    %s) opts=%q; words=%q ;;\n", s.name, strings.Join(opts, " "), strings.Join(s.words, " "))
	}
	fmt.Fprint(w, "  esac\n  case \"$prev\" in\n")
	seen := map[string]bool{}
	for _, s := range all {
		for _, o := range s.options {
			if len(o.values) > 0 && !seen[o.name] {
				seen[o.name] = true
				fmt.Fprintf(w, "    --%s) COMPREPLY=($(compgen -W %q -- \"$cur\")); return ;;\n", o.name, strings.Join(o.values, " "))
			}
		}
	}
	fmt.Fprint(w, "  esac\n")
	fmt.Fprint(w, "  if [[ \"$cur\" == -* ]]; then\n    COMPREPLY=($(compgen -W \"$opts\" -- \"$cur\"))\n")
	fmt.Fprint(w, "  elif [ \"$COMP_CWORD\" -eq 2 ] && [ -n \"$words\" ]; then\n    COMPREPLY=($(compgen -W \"$words\" -- \"$cur\"))\n")
	fmt.Fprint(w, "  else\n    COMPREPLY=($(compgen -f -- \"$cur\"))\n  fi\n}\n")
	fmt.Fprint(w, "complete -F _cultchworks cultchworks\n")
}

// zshText escapes text for a zsh spec in single quotes: the brackets and colons it reads
// as syntax, and the quote itself.
func zshText(s string) string {
	r := strings.NewReplacer(`\`, `\\`, "[", `\[`, "]", `\]`, ":", `\:`, "'", `'\''`)
	return r.Replace(s)
}

func writeZsh(w io.Writer, all []spec) {
	fmt.Fprint(w, "#compdef cultchworks\n# zsh completion for cultchworks: put it on $fpath as _cultchworks\n")
	fmt.Fprint(w, "_cultchworks() {\n  local -a cmds\n  cmds=(\n")
	for _, s := range all {
		fmt.Fprintf(w, "    '%s:%s'\n", s.name, zshText(s.about))
	}
	fmt.Fprint(w, "  )\n  if (( CURRENT == 2 )); then\n    _describe 'command' cmds\n    return\n  fi\n")
	fmt.Fprint(w, "  case $words[2] in\n")
	for _, s := range all {
		fmt.Fprintf(w, "    %s)\n      _arguments -s \\\n", s.name)
		for _, o := range s.options {
			arg := ""
			if o.takes {
				arg = ":" + o.name + ":"
				switch {
				case len(o.values) > 0:
					arg += "(" + strings.Join(o.values, " ") + ")"
				case o.file:
					arg += "_files"
				default:
					arg += " "
				}
			}
			fmt.Fprintf(w, "        '--%s[%s]%s' \\\n", o.name, zshText(o.usage), arg)
		}
		if len(s.words) > 0 {
			fmt.Fprintf(w, "        '1:word:(%s)' \\\n", strings.Join(s.words, " "))
		}
		fmt.Fprint(w, "        '*:file:_files'\n      ;;\n")
	}
	fmt.Fprint(w, "  esac\n}\n_cultchworks \"$@\"\n")
}

// fishText quotes text for fish in single quotes.
func fishText(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, "'", `\'`).Replace(s) + "'"
}

func writeFish(w io.Writer, all []spec) {
	fmt.Fprint(w, "# fish completion for cultchworks: put it in ~/.config/fish/completions\n")
	fmt.Fprint(w, "complete -c cultchworks -f\n")
	for _, s := range all {
		fmt.Fprintf(w, "complete -c cultchworks -n __fish_use_subcommand -a %s -d %s\n", s.name, fishText(s.about))
	}
	for _, s := range all {
		cond := "'__fish_seen_subcommand_from " + s.name + "'"
		for _, o := range s.options {
			line := fmt.Sprintf("complete -c cultchworks -n %s -l %s -d %s", cond, o.name, fishText(o.usage))
			switch {
			case len(o.values) > 0:
				line += " -xa " + fishText(strings.Join(o.values, " "))
			case o.file:
				line += " -r -F"
			case o.takes:
				line += " -x"
			}
			fmt.Fprintln(w, line)
		}
		if len(s.words) > 0 {
			fmt.Fprintf(w, "complete -c cultchworks -n %s -a %s\n", cond, fishText(strings.Join(s.words, " ")))
		} else {
			fmt.Fprintf(w, "complete -c cultchworks -n %s -F\n", cond)
		}
	}
}
