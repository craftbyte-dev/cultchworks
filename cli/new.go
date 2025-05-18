package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/cultchworks/farm"
)

func init() {
	register("new", command{
		about:   "start a farm record with its areas, ready for the record command to add lots to",
		usage:   "cultchworks new --name NAME --area NAME:CLASS[:TRESTLESxBAGS] ... [--out FILE]",
		example: "cultchworks new --name \"Kestrel Bank\" --area \"North Flat:A:80x6\" --area \"Pool:B\"",
		run:     newCommand,
	})
	register("schema", command{
		about:   "write the JSON Schema of a farm record, for an editor to check a record as it is typed",
		usage:   "cultchworks schema [--out FILE]",
		example: "cultchworks schema --out farm.schema.json",
		run:     schemaCommand,
	})
}

// areaList gathers repeated --area options.
type areaList []string

func (a *areaList) String() string     { return strings.Join(*a, ", ") }
func (a *areaList) Set(v string) error { *a = append(*a, v); return nil }

// parseArea reads NAME:CLASS or NAME:CLASS:TRESTLESxBAGS.
func parseArea(text string) (farm.Area, error) {
	parts := strings.Split(text, ":")
	if len(parts) < 2 || len(parts) > 3 || strings.TrimSpace(parts[0]) == "" {
		return farm.Area{}, usagef("--area: %q is not NAME:CLASS or NAME:CLASS:TRESTLESxBAGS", text)
	}
	a := farm.Area{Name: strings.TrimSpace(parts[0]), Class: strings.TrimSpace(parts[1])}
	if len(parts) == 3 {
		t, b, ok := strings.Cut(strings.ToLower(parts[2]), "x")
		nt, errT := strconv.Atoi(strings.TrimSpace(t))
		nb, errB := strconv.Atoi(strings.TrimSpace(b))
		if !ok || errT != nil || errB != nil || nt < 1 || nb < 1 || nt > 100000 || nb > 100 {
			return farm.Area{}, usagef("--area: %q is not trestles x bags, such as 80x6", parts[2])
		}
		a.Trestles, a.PerTrestle = nt, nb
	}
	return a, nil
}

// writeOut writes data to a file and says so, or writes it here.
func writeOut(c *call, path string, data []byte) error {
	if path == "" {
		_, err := c.out.Write(data)
		return err
	}
	if _, err := os.Stat(path); err == nil {
		return usagef("--out: %s is there already; give a new file", path)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}
	fmt.Fprintf(c.out, "Wrote %s.\n", path)
	return nil
}

func newCommand(c *call) error {
	fs := c.options()
	name := fs.String("name", "", "the farm's name")
	var areas areaList
	fs.Var(&areas, "area", "an area as NAME:CLASS or NAME:CLASS:TRESTLESxBAGS; give one --area for each")
	out := fs.String("out", "", "write the record to a new file instead of here")
	if err := c.parseNone(fs); err != nil {
		return err
	}
	if strings.TrimSpace(*name) == "" {
		return usagef("give the farm's --name")
	}
	if len(areas) == 0 {
		return usagef("give at least one --area")
	}
	rec := farm.Farm{Name: strings.TrimSpace(*name), Areas: []farm.Area{}, Lots: []farm.Lot{}}
	for _, text := range areas {
		a, err := parseArea(text)
		if err != nil {
			return err
		}
		rec.Areas = append(rec.Areas, a)
	}
	if ps := farm.Check(rec); len(ps) > 0 {
		return usagef("%s", ps[0])
	}
	data, err := rec.Marshal()
	if err != nil {
		return err
	}
	return writeOut(c, *out, data)
}

func schemaCommand(c *call) error {
	fs := c.options()
	out := fs.String("out", "", "write the schema to a new file instead of here")
	if err := c.parseNone(fs); err != nil {
		return err
	}
	data, err := json.MarshalIndent(farm.Schema(), "", "  ")
	if err != nil {
		return err
	}
	return writeOut(c, *out, append(data, '\n'))
}
