package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

const costs = "../../examples/costs.json"

func TestCostTheRecord(t *testing.T) {
	r := run("cost", record, "--prices", costs, "--on", "2025-01-31", "--price", "6.50")
	code(t, r, cli.OK)
	has(t, r,
		"  lot     species  seed      bags and labour  grading  purifying  total      a dozen",
		"  B23-05  pacific  £1305.00  £8075.64         £577.68  £1883.00   £11841.32  £2.05",
		"  B24-07  pacific  £2175.00  £1283.79         £360.00  £0.00      £3818.79   £0.37",
		"  M24-03  mussel   £270.00   £0.00            £669.60  £259.00    £1198.60   £0.07",
		"Saltings Oysters on 2025-01-31: £37337.03, of which £22308.56 on 1422.3 bag-years at £15.68 each.")
	// At £2 a dozen the three oldest lots have cost more than they fetch.
	r = run("cost", record, "--prices", costs, "--on", "2025-01-31", "--price", "2")
	code(t, r, cli.Findings)
	has(t, r, "Check: B23-05 has cost £2.05 a dozen, over the £2.00 it sells at.",
		"Check: N23-09 has cost £2.02 a dozen, over the £2.00 it sells at.")
	if n := strings.Count(r.out, "Check:"); n != 3 {
		t.Errorf("%d findings", n)
	}
}

// A lot not yet down is left out, and an earlier day costs less.
func TestCostEarlier(t *testing.T) {
	r := run("cost", record, "--prices", costs, "--on", "2024-04-30", "--format", "json")
	code(t, r, cli.OK)
	var doc struct {
		On       string
		Currency string
		Lots     []map[string]any
		Total    float64
	}
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, l := range doc.Lots {
		ids = append(ids, l["lot"].(string))
	}
	if strings.Join(ids, " ") != "B23-05 C23-06 B24-04 N23-09 M24-03" || doc.Currency != "£" || !(doc.Total > 0 && doc.Total < 37337.03) {
		t.Errorf("%v %+v", ids, doc)
	}
}

func TestCostRefuses(t *testing.T) {
	refused(t, run("cost", record), "give one farm record and its --prices")
	refused(t, run("cost", "--prices", costs), "give one farm record")
	for _, p := range []string{"0", "-1", "six", "1e7"} {
		refused(t, run("cost", record, "--prices", costs, "--price", p), "--price")
	}
	code(t, run("cost", record, "--prices", "missing.json"), cli.Failed)
	r := run("cost", record, "--prices", writeSheet(t, `{"currency": "£", "bag_years": 5, "seed_per_thousand": {"pacific": 1}}`))
	code(t, r, cli.Failed)
	if !strings.Contains(r.err, "no seed price for native oyster") {
		t.Errorf("%q", r.err)
	}
	r = run("cost", record, "--prices", writeSheet(t, `{"currency": ""}`))
	code(t, r, cli.Failed)
	if !strings.Contains(r.err, "no currency") {
		t.Errorf("%q", r.err)
	}
}
