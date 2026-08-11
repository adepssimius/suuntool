package output

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestProjectJSON_ArrayRoot(t *testing.T) {
	in := []byte(`[{"a":1,"b":2,"c":3},{"a":10,"b":20,"c":30}]`)
	out, err := projectJSON(in, []string{"a", "c"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("output not valid JSON: %v\n%s", err, out)
	}
	want := []map[string]any{
		{"a": float64(1), "c": float64(3)},
		{"a": float64(10), "c": float64(30)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v want %v", got, want)
	}
}

func TestProjectJSON_ItemsWrapper(t *testing.T) {
	in := []byte(`{"items":[{"a":1,"b":2}],"until":99}`)
	out, err := projectJSON(in, []string{"a"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if got["until"] != float64(99) {
		t.Errorf("wrapper key 'until' lost: %v", got)
	}
	items, ok := got["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("items missing or wrong: %v", got["items"])
	}
	item := items[0].(map[string]any)
	if _, hasB := item["b"]; hasB {
		t.Errorf("expected 'b' to be dropped: %v", item)
	}
	if item["a"] != float64(1) {
		t.Errorf("expected a=1, got %v", item)
	}
}

func TestProjectJSON_ObjectRoot(t *testing.T) {
	in := []byte(`{"key":"abc","name":"X","total":42}`)
	out, err := projectJSON(in, []string{"key", "total"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got["key"] != "abc" || got["total"] != float64(42) {
		t.Errorf("missing fields: %v", got)
	}
	if _, hasName := got["name"]; hasName {
		t.Errorf("'name' should be dropped: %v", got)
	}
}

func TestProjectJSON_EmptyFieldsIsPassthrough(t *testing.T) {
	in := []byte(`{"a":1}`)
	out, err := projectJSON(in, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != string(in) {
		t.Errorf("expected passthrough, got %s", out)
	}
}

func TestProjectJSON_UnknownFieldsSilentlyDropped(t *testing.T) {
	in := []byte(`[{"a":1}]`)
	out, err := projectJSON(in, []string{"a", "nope"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0]["a"] != float64(1) || len(got[0]) != 1 {
		t.Errorf("expected only 'a':1, got %v", got)
	}
}

// --exclude exists because naming the ~50 keys you want in order to shed two
// fat ones is not a usable interface.
func TestProjectJSON_ExcludeDropsNamedKeys(t *testing.T) {
	in := []byte(`{"key":"w1","startTime":1,"polyline":"HUGE","extensions":["big"]}`)
	out, err := projectJSON(in, nil, []string{"polyline", "extensions"})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if _, ok := got["polyline"]; ok {
		t.Fatalf("polyline should be gone: %s", out)
	}
	if _, ok := got["extensions"]; ok {
		t.Fatalf("extensions should be gone: %s", out)
	}
	if got["key"] != "w1" || got["startTime"] != float64(1) {
		t.Fatalf("unrelated keys must survive: %s", out)
	}
}

func TestProjectJSON_ExcludeAppliesPerItemAndKeepsWrapper(t *testing.T) {
	in := []byte(`{"items":[{"key":"w1","polyline":"HUGE"},{"key":"w2","polyline":"HUGE"}],"until":42}`)
	out, err := projectJSON(in, nil, []string{"polyline"})
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Items []map[string]any `json:"items"`
		Until int              `json:"until"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got.Until != 42 {
		t.Fatalf("pagination cursor must survive: %s", out)
	}
	for _, it := range got.Items {
		if _, ok := it["polyline"]; ok {
			t.Fatalf("polyline should be gone from every item: %s", out)
		}
		if it["key"] == nil {
			t.Fatalf("key should survive: %s", out)
		}
	}
}

func TestProjectJSON_FieldsThenExclude(t *testing.T) {
	in := []byte(`{"a":1,"b":2,"c":3}`)
	out, err := projectJSON(in, []string{"a", "b"}, []string{"b"})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got["a"] != float64(1) {
		t.Fatalf("keep-then-drop should leave only a: %s", out)
	}
}

func TestProjectJSON_UnknownNamesAreIgnored(t *testing.T) {
	in := []byte(`{"a":1}`)
	out, err := projectJSON(in, nil, []string{"nosuchkey"})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatal(err)
	}
	if got["a"] != float64(1) {
		t.Fatalf("excluding a missing key must be a no-op: %s", out)
	}
}

// Writing to a file is exactly when the payload is big enough to want
// projecting, so -o must not silently discard it.
func TestRenderToFile_AppliesProjection(t *testing.T) {
	path := t.TempDir() + "/out.json"
	v := map[string]any{"key": "w1", "polyline": "HUGE"}
	if err := RenderToFile(path, v, Opts{Format: "json", Exclude: []string{"polyline"}}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "polyline") {
		t.Fatalf("-o path dropped the projection: %s", b)
	}
	if !strings.Contains(string(b), "w1") {
		t.Fatalf("projected file lost its content: %s", b)
	}
}
