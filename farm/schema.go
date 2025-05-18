package farm

// Schema is a JSON Schema for the record, for editors that check a file as it is typed.
// Read and Check hold the rules a schema cannot: names that must match, counts that must
// add up, and days in order.
func Schema() map[string]any {
	str := map[string]any{"type": "string", "minLength": 1}
	day := map[string]any{"type": "string", "pattern": `^\d{4}-\d{2}-\d{2}$`}
	count := map[string]any{"type": "integer", "minimum": 0}
	positive := map[string]any{"type": "number", "exclusiveMinimum": 0}
	area := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"name", "class"},
		"properties": map[string]any{
			"name":             str,
			"class":            map[string]any{"enum": Classes},
			"trestles":         count,
			"bags_per_trestle": count,
		},
	}
	event := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"on", "kind"},
		"properties": map[string]any{
			"on":      day,
			"kind":    map[string]any{"enum": Kinds},
			"count":   count,
			"size_mm": positive,
			"area":    str,
			"kg":      positive,
		},
	}
	lot := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"id", "species", "area", "placed", "count", "size_mm"},
		"properties": map[string]any{
			"id":      str,
			"species": str,
			"area":    str,
			"placed":  day,
			"count":   map[string]any{"type": "integer", "minimum": 1},
			"size_mm": positive,
			"events":  map[string]any{"type": "array", "items": event},
		},
	}
	return map[string]any{
		"$schema":              "https://json-schema.org/draft/2020-12/schema",
		"title":                "cultchworks farm record",
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"farm", "areas", "lots"},
		"properties": map[string]any{
			"farm":  str,
			"areas": map[string]any{"type": "array", "items": area},
			"lots":  map[string]any{"type": "array", "items": lot},
		},
	}
}
