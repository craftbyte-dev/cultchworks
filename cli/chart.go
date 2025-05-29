package cli

import (
	"bytes"
	"os"

	"github.com/craftbyte-dev/cultchworks/svg"
	"github.com/craftbyte-dev/cultchworks/units"
)

// drawTo writes a chart to a new file, refusing one that is there already.
func drawTo(path string, ch svg.Chart) error {
	if _, err := os.Stat(path); err == nil {
		return usagef("--svg: %s is there already; give a new file", path)
	}
	var b bytes.Buffer
	if err := ch.Write(&b); err != nil {
		return err
	}
	return os.WriteFile(path, b.Bytes(), 0o644)
}

// inUnits gives a base value in the system's unit for its kind.
func inUnits(u units.System, v float64, kind units.Kind) float64 {
	w, err := units.To(v, kind, u.Unit(kind))
	if err != nil {
		// every unit a system names is a unit of its kind; a test holds it so
		panic(err)
	}
	return w
}
