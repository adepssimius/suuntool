package mcp

import (
	"encoding/json"

	"github.com/tajchert/suuntool/internal/api"
	"github.com/tajchert/suuntool/internal/output"
)

// projectView reshapes a tool's structured result per its fields/exclude args.
//
// Suunto has no server-side field selection — the only `fields` parameter in
// the API family is on DELETE .../attributes, and it selects which attributes
// to clear — so this is client-side filtering after decode. It still earns its
// keep here: polyline and extensions dominate both the detail response and a
// list page, and dropping them is the difference between a reply that fits the
// MCP response cap and one that doesn't.
//
// Semantics are output.Project's, shared with the CLI's --fields/--exclude so
// the two surfaces can't drift.
func projectView(v any, fields, exclude []string) (any, error) {
	if len(fields) == 0 && len(exclude) == 0 {
		return v, nil
	}
	raw, err := output.Project(v, fields, exclude)
	if err != nil {
		return nil, &api.Error{Code: "USAGE", Message: "project result: " + err.Error(), Exit: 2}
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, &api.Error{Code: "USAGE", Message: "decode projected result: " + err.Error(), Exit: 2}
	}
	return out, nil
}

// heavyFields are omitted from workout responses unless the caller asks for
// them. polyline and extensions together are most of the bytes in both the
// list page and the detail response, and an agent asking an attribute-oriented
// question — when did I run, what was it tagged — needs neither.
var heavyFields = []string{"polyline", "extensions"}

// resolveExclude picks the exclude list for a workout tool call.
//
// The default omission applies only when the caller expressed no preference.
// Any explicit fields or exclude means they have thought about the shape they
// want, and second-guessing that would be worse than the bytes it saves.
func resolveExclude(fields, exclude []string, includeHeavy bool) []string {
	if includeHeavy || len(fields) > 0 || len(exclude) > 0 {
		return exclude
	}
	return heavyFields
}
