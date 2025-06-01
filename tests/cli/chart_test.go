package cli_test

import (
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

// chart reads a drawn chart back: the texts on it joined with bars, and the number of
// points on its line.
func chart(t *testing.T, path string) (texts string, points int) {
	t.Helper()
	fh, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer fh.Close()
	dec := xml.NewDecoder(fh)
	var out []string
	inText := false
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("%s is not XML: %v", path, err)
		}
		switch x := tok.(type) {
		case xml.StartElement:
			inText = x.Name.Local == "text"
			if x.Name.Local == "polyline" {
				for _, a := range x.Attr {
					if a.Name.Local == "points" {
						points += len(strings.Fields(a.Value))
					}
				}
			}
		case xml.CharData:
			if inText {
				out = append(out, string(x))
			}
		case xml.EndElement:
			inText = false
		}
	}
	return "|" + strings.Join(out, "|") + "|", points
}

func TestGrowDrawsTheShell(t *testing.T) {
	p := filepath.Join(t.TempDir(), "grow.svg")
	r := run("grow", "--species", "pacific", "--seed", "12mm", "--start", "2025-04-01", "--water", ukWater, "--svg", p)
	code(t, r, cli.OK)
	has(t, r, "It reaches 75 mm on 2026-08-15, after 501 days.", "Drew the growth in "+p+".")
	texts, points := chart(t, p)
	// Two years a day at a time, the first day and the last both drawn.
	if points != 731 {
		t.Errorf("%d points", points)
	}
	for _, want := range []string{"|Pacific oyster, shell length|", "|mm|", "|grown to 75 mm|", "|2026-08-15|", "|Apr 2025|", "|80|"} {
		if !strings.Contains(texts, want) {
			t.Errorf("the chart lacks %q: %s", want, texts)
		}
	}
	// Short of its size, nothing is marked; in inches the axis is in inches.
	q := filepath.Join(t.TempDir(), "short.svg")
	code(t, run("grow", "--species", "pacific", "--seed", "12mm", "--start", "2025-04-01", "--water", ukWater,
		"--months", "6", "--units", "us", "--svg", q), cli.Findings)
	texts, _ = chart(t, q)
	if !strings.Contains(texts, "|in|") || !strings.Contains(texts, "|grown to 2.95 in|") || strings.Contains(texts, "2026") {
		t.Errorf("%s", texts)
	}
	refused(t, run("grow", "--species", "pacific", "--seed", "12mm", "--start", "2025-04-01", "--water", ukWater, "--svg", p),
		"is there already")
}

func TestWaterDrawsTheDailyMeans(t *testing.T) {
	p := filepath.Join(t.TempDir(), "water.svg")
	r := run("water", seaLog, "--species", "native", "--svg", p, "--format", "json")
	code(t, r, cli.Findings)
	texts, points := chart(t, p)
	// The log has a gap of five days in October, so it has a mean for 361 days of 366.
	if points != 361 {
		t.Errorf("%d points", points)
	}
	for _, want := range []string{"|Daily mean sea temperature|", "|C|", "|Native oyster stops growing under 6 C|",
		"|grows fastest at 17 C|", "|spawns at 15 C|", "|Jan 2024|", "|Dec 2024|"} {
		if !strings.Contains(texts, want) {
			t.Errorf("the chart lacks %q: %s", want, texts)
		}
	}
	has(t, run("water", seaLog, "--svg", filepath.Join(t.TempDir(), "w.svg")), "Drew the daily means in ")
}
