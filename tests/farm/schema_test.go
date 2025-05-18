package farm_test

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/craftbyte-dev/cultchworks/farm"
)

// conforms walks a value against a schema the way an editor would for the parts the
// schema uses: objects, their properties, required keys, arrays of items and enums. It
// gives what does not fit.
func conforms(where string, v any, schema map[string]any) []string {
	var out []string
	switch x := v.(type) {
	case map[string]any:
		props, _ := schema["properties"].(map[string]any)
		for k, sub := range x {
			s, ok := props[k].(map[string]any)
			if !ok {
				out = append(out, where+"."+k+" is not in the schema")
				continue
			}
			out = append(out, conforms(where+"."+k, sub, s)...)
		}
		req, _ := schema["required"].([]string)
		for _, k := range req {
			if _, ok := x[k]; !ok {
				out = append(out, where+" lacks "+k)
			}
		}
	case []any:
		items, _ := schema["items"].(map[string]any)
		for _, e := range x {
			out = append(out, conforms(where+"[]", e, items)...)
		}
	case string:
		if enum, ok := schema["enum"].([]string); ok && !slices.Contains(enum, x) {
			out = append(out, where+" is "+x+", not in the enum")
		}
	}
	return out
}

func TestTheExampleFitsTheSchema(t *testing.T) {
	data, err := os.ReadFile("../../examples/saltings.json")
	if err != nil {
		t.Fatal(err)
	}
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	if bad := conforms("record", v, farm.Schema()); len(bad) != 0 {
		t.Errorf("%v", bad)
	}
	// Planted slips are caught, so the walk is not passing by reading nothing.
	v.(map[string]any)["lots"].([]any)[0].(map[string]any)["sise_mm"] = 3
	v.(map[string]any)["areas"].([]any)[0].(map[string]any)["class"] = "D"
	delete(v.(map[string]any)["lots"].([]any)[1].(map[string]any), "placed")
	if bad := conforms("record", v, farm.Schema()); len(bad) != 3 {
		t.Errorf("the walk found %v", bad)
	}
}

func TestSchemaMatchesTheReader(t *testing.T) {
	s := farm.Schema()
	if s["additionalProperties"] != false {
		t.Error("the schema lets in keys Read refuses")
	}
	b, err := json.Marshal(s)
	if err != nil || len(b) < 500 {
		t.Errorf("%v %d", err, len(b))
	}
}
