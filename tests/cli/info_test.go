package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/craftbyte-dev/cultchworks/cli"
)

const record = "../../examples/saltings.json"

func TestInfo(t *testing.T) {
	r := run("info", record, "--on", "2025-01-31")
	code(t, r, cli.OK)
	has(t, r, "lot     species  area        placed      alive   size   survival  harvested",
		"B23-05  pacific  Bay 3       2023-05-02  1300    78 mm  77%       68000, 5.38 t",
		"O24-05  pacific  Creek       2024-05-06  35600   40 mm  89%       none",
		"M24-03  mussel   Longline 1  2024-03-18  127600  46 mm  73%       90000, 0.74 t",
		"Saltings Oysters on 2025-01-31.", "Bay 3, class A: 230100 alive in 4 lots, 1181 of its 1260 bags.",
		"Outfall, class C: 0 alive in 0 lots, 0 of its 200 bags.", "Longline 1, class A: 127600 alive in 1 lot.")
	// Before the Outfall lot was moved, it stood there.
	has(t, run("info", record, "--on", "2024-12-31"), "O24-05  pacific  Outfall", "Outfall, class C: 35600 alive in 1 lot")
	// Lots not yet placed are left out; without --on the record's last day is taken.
	r = run("info", record, "--on", "2023-07-01")
	if indexOf(r.out, "B24-04") >= 0 {
		t.Errorf("%s", r.out)
	}
	has(t, run("info", record), "Saltings Oysters on 2025-02-24.")
	has(t, run("info", record, "--units", "us"), "68000, 5.93 short tons", "3.07 in")
}

func TestInfoJSON(t *testing.T) {
	var doc struct {
		On    string `json:"on"`
		Areas []struct {
			Area  string `json:"area"`
			Bags  int    `json:"bags"`
			Room  int    `json:"room_bags"`
			Alive int    `json:"alive"`
		} `json:"areas"`
		Lots []struct {
			Lot  string `json:"lot"`
			Bags *int   `json:"bags"`
		} `json:"lots"`
	}
	r := run("info", record, "--format", "json", "--on", "2025-01-31")
	code(t, r, cli.OK)
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || doc.On != "2025-01-31" || len(doc.Areas) != 4 ||
		doc.Areas[0].Bags != 1181 || doc.Areas[0].Room != 1260 || len(doc.Lots) != 8 || doc.Lots[0].Bags == nil ||
		doc.Lots[6].Bags != nil {
		t.Errorf("%v %+v", err, doc)
	}
}

func TestInfoRefusals(t *testing.T) {
	refused(t, run("info"), "give one farm record")
	refused(t, run("info", record, "--on", "someday"), "--on")
	code(t, run("info", "missing.json"), cli.Failed)
	r := run("info", writeSheet(t, `{"farm": "A", "lot": []}`))
	code(t, r, cli.Failed)
	if indexOf(r.err, `unknown field "lot"`) < 0 {
		t.Errorf("%s", r.err)
	}
}
