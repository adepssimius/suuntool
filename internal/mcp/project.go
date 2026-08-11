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
