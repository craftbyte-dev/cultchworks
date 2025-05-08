package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

func TestPlanFromTheLog(t *testing.T) {
	r := run("plan", record, "--log", seaLog, "--on", "2025-01-31")
	code(t, r, cli.OK)
	has(t, r, "lot     species  area        now    market  ready             count then  weight then",
		"B23-05  pacific  Bay 3       88 mm  75 mm   2025-01-31        1300        0.14 t",
		"B24-07  pacific  Bay 3       36 mm  75 mm   2025-11-21        112900      8.04 t",
		"K24-06  manila   Creek       20 mm  35 mm   not in 18 months",
		"Grown from each lot's last grading in the water logged in bay3-temps.csv, losing 10% of the stock a year.",
		"Jul 2025: 2 lots, 125975, 8.98 t.")
	// No losses: the stock reaching market is all of it.
	has(t, run("plan", record, "--log", seaLog, "--on", "2025-01-31", "--loss", "0"),
		"B24-07  pacific  Bay 3       36 mm  75 mm   2025-11-21        122900")
}

func TestPlanFromMonthlyWater(t *testing.T) {
	r := run("plan", record, "--water", "8,8,9,11,14,17,19,19,17,14,11,9", "--months", "6", "--units", "us")
	code(t, r, cli.OK)
	has(t, r, "B24-07  pacific  Bay 3       1.58 in  2.95 in  not in 6 months", "Feb 2025: 3 lots, 68900, 2.08 short tons.")
	// Colder water and the summer lots slip.
	has(t, run("plan", record, "--water", "6,6,7,9,11,13,15,15,13,11,9,7", "--months", "6"),
		"B24-04  pacific  Bay 3       57 mm  75 mm   not in 6 months", "O24-05  pacific  Creek       63 mm  75 mm   not in 6 months")
}

func TestPlanJSON(t *testing.T) {
	var doc struct {
		Lots []struct {
			Lot   string  `json:"lot"`
			Ready *string `json:"ready"`
		} `json:"lots"`
		By []struct {
			Month string `json:"month"`
			Lots  int    `json:"lots"`
		} `json:"by_month"`
	}
	r := run("plan", record, "--log", seaLog, "--on", "2025-01-31", "--format", "json")
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || len(doc.Lots) != 8 || doc.Lots[7].Ready != nil ||
		len(doc.By) != 4 || doc.By[0].Month != "2025-01" || doc.By[0].Lots != 3 {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestPlanRefusals(t *testing.T) {
	refused(t, run("plan"), "give one farm record")
	refused(t, run("plan", record), "--water or --log")
	refused(t, run("plan", record, "--log", seaLog, "--months", "0"), "--months")
	refused(t, run("plan", record, "--log", seaLog, "--loss", "100"), "--loss")
	refused(t, run("plan", record, "--water", "8,8,9"), "twelve")
	refused(t, run("plan", record, "--log", seaLog, "--on", "June"), "--on")
	code(t, run("plan", record, "--log", "missing.csv"), cli.Failed)
	code(t, run("plan", "missing.json", "--log", seaLog), cli.Failed)
}
