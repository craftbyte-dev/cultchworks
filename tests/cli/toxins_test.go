package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

const toxinResults = "../../examples/toxin-results.csv"

func TestToxinsTheExample(t *testing.T) {
	r := run("toxins", toxinResults)
	code(t, r, cli.Findings)
	has(t, r, "area     status        ASP          PSP   DSP   last sampled",
		"Outfall  shut for ASP  27.5 (138%)  <LOD  <LOD  2025-02-26",
		"Bay 3    open          <LOD         <LOD  <LOD  2025-02-24",
		"Check: Outfall is shut for ASP since 2025-02-12, at most 49.7 mg/kg.")
	r = run("toxins", toxinResults, "--on", "2024-05-20")
	code(t, r, cli.Findings)
	has(t, r, "Creek    shut for PSP  <LOD  1280 (160%)  <LOD  2024-05-14",
		"Check: Creek is shut for PSP since 2024-05-07, at most 1280 µg STX eq/kg.")
	code(t, run("toxins", toxinResults, "--on", "2024-06-30"), cli.OK)
}

func TestToxinsHistory(t *testing.T) {
	r := run("toxins", toxinResults, "--history")
	code(t, r, cli.Findings)
	has(t, r, "Creek    PSP    2024-05-07  2024-05-28  21    1280 µg STX eq/kg on 2024-05-14",
		"Bay 3    DSP    2024-07-15  2024-08-12  28    443 µg OA eq/kg on 2024-07-22",
		"Outfall  ASP    2025-02-12  still shut  14    49.7 mg/kg on 2025-02-19",
		"3 closures to 2025-02-26, 63 area days shut in all.")
	// A day before the Outfall's worst result never quotes it.
	r = run("toxins", toxinResults, "--history", "--on", "2025-02-13")
	has(t, r, "Outfall  ASP    2025-02-12  still shut  1     41.4 mg/kg on 2025-02-12")
	if strings.Contains(r.out, "49.7") {
		t.Errorf("a later result leaked in:\n%s", r.out)
	}
	// Two clear results a fortnight apart keep the Creek shut into June.
	has(t, run("toxins", toxinResults, "--history", "--apart", "14d", "--on", "2024-07-01"),
		"Creek  PSP    2024-05-07  2024-06-04  28")
}

func TestToxinsStale(t *testing.T) {
	r := run("toxins", toxinResults, "--on", "2025-01-08")
	code(t, r, cli.Findings)
	has(t, r, "Check: Creek has no result since 2024-12-10, 29 days before 2025-01-08.")
	code(t, run("toxins", toxinResults, "--on", "2025-01-08", "--stale", "30d"), cli.OK)
}

func TestToxinsJSON(t *testing.T) {
	var doc struct {
		Areas []struct {
			Area string   `json:"area"`
			Open bool     `json:"open"`
			Shut []string `json:"shut_for"`
			ASP  struct {
				Value    float64 `json:"value"`
				Detected bool    `json:"detected"`
			} `json:"ASP"`
		} `json:"areas"`
		Findings []string `json:"findings"`
	}
	r := run("toxins", toxinResults, "--format", "json")
	code(t, r, cli.Findings)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || len(doc.Areas) != 3 || doc.Areas[2].Open ||
		len(doc.Areas[2].Shut) != 1 || doc.Areas[2].ASP.Value != 27.5 || !doc.Areas[2].ASP.Detected ||
		!doc.Areas[0].Open || doc.Areas[0].Shut == nil || len(doc.Findings) != 1 {
		t.Errorf("%v %+v", err, doc)
	}
	var hist struct {
		Closures []struct {
			Opened string  `json:"opened"`
			Days   float64 `json:"days"`
		} `json:"closures"`
	}
	r = run("toxins", toxinResults, "--history", "--format", "json")
	if err := json.Unmarshal([]byte(r.out), &hist); err != nil || len(hist.Closures) != 3 ||
		hist.Closures[0].Opened != "2024-05-28" || hist.Closures[2].Opened != "" || hist.Closures[2].Days != 14 {
		t.Errorf("%v %+v", err, hist)
	}
}

func TestToxinsRefusals(t *testing.T) {
	refused(t, run("toxins"), "give one results file")
	refused(t, run("toxins", toxinResults, "--apart", "0d"), "--apart")
	refused(t, run("toxins", toxinResults, "--stale", "never"), "--stale")
	refused(t, run("toxins", toxinResults, "--on", "soon"), "--on")
	code(t, run("toxins", toxinResults, "--on", "2023-01-01"), cli.Failed)
	code(t, run("toxins", "missing.csv"), cli.Failed)
	code(t, run("toxins", writeSheet(t, "date,area,toxin,result\n2024-01-01,A,NSP,1\n")), cli.Failed)
}
