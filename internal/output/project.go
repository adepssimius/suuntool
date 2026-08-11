package output

import (
	"encoding/json"
)

// Project encodes v to JSON and reshapes it per fields/exclude, returning the
// result. Exported so non-CLI render paths (the MCP adapter) reshape payloads
// with exactly the same semantics as --fields/--exclude rather than growing a
// second, subtly different filter.
func Project(v any, fields, exclude []string) (json.RawMessage, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return projectJSON(raw, fields, exclude)
}

// projectJSON reshapes a JSON-encoded value by keeping only `fields` and/or
// dropping `exclude`.
//
// The two are complementary rather than redundant. Keeping is right when you
// know the handful of keys you want; dropping is right when a couple of keys
// carry nearly all the bytes — a workout's polyline and extensions dominate
// both the detail response and a list page, and naming the ~50 keys you want
// in order to shed those two is not a usable interface.
//
// Shape rules:
//   - Top-level JSON array: project each element (each must be a JSON object;
//     non-object elements are passed through unchanged).
//   - Top-level JSON object with an "items" array: project each item, leave
//     the wrapper (e.g. "until" pagination cursor) intact.
//   - Top-level JSON object without "items": project the object itself.
//
// Names that match nothing are silently ignored in both lists — they simply
// don't appear, or aren't there to remove. This mirrors how `jq '{key, total}'`
// and `jq 'del(.foo)'` behave.
func projectJSON(in []byte, fields, exclude []string) ([]byte, error) {
	if len(fields) == 0 && len(exclude) == 0 {
		return in, nil
	}
	var v any
	if err := json.Unmarshal(in, &v); err != nil {
		return nil, err
	}
	projected := projectValue(v, fields, exclude)
	out, err := json.MarshalIndent(projected, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

func projectValue(v any, fields, exclude []string) any {
	switch x := v.(type) {
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = projectObject(item, fields, exclude)
		}
		return out
	case map[string]any:
		if items, ok := x["items"].([]any); ok {
			out := make(map[string]any, len(x))
			for k, val := range x {
				out[k] = val
			}
			projected := make([]any, len(items))
			for i, item := range items {
				projected[i] = projectObject(item, fields, exclude)
			}
			out["items"] = projected
			return out
		}
		return projectObject(x, fields, exclude)
	default:
		return v
	}
}

// projectObject keeps `fields` (when non-empty) and then removes `exclude`,
// when v is a JSON object; otherwise returns v unchanged. Keep runs before
// drop so that passing both narrows in the order a reader expects.
func projectObject(v any, fields, exclude []string) any {
	obj, ok := v.(map[string]any)
	if !ok {
		return v
	}
	out := obj
	if len(fields) > 0 {
		out = make(map[string]any, len(fields))
		for _, f := range fields {
			if val, ok := obj[f]; ok {
				out[f] = val
			}
		}
	}
	if len(exclude) == 0 {
		return out
	}
	kept := make(map[string]any, len(out))
	for k, val := range out {
		kept[k] = val
	}
	for _, e := range exclude {
		delete(kept, e)
	}
	return kept
}
