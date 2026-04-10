package drakon

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// helper builds JSON from a diagram map.
func toJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}

// items helper builds an items map from pairs.
func items(pairs ...any) map[string]any {
	m := make(map[string]any, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		m[pairs[i].(string)] = pairs[i+1]
	}
	return m
}

func diagram(its map[string]any) map[string]any {
	return map[string]any{"items": its, "type": "drakon"}
}

func TestValidate_MinimalCharts(t *testing.T) {
	tests := []struct {
		name      string
		input     any
		wantValid bool
	}{
		{"empty items", map[string]any{"items": map[string]any{}, "type": "drakon"}, true},
		{"minimal branch+end", diagram(items(
			"1", map[string]any{"type": "branch", "branchId": 1, "one": "2", "content": "<p>Start</p>"},
			"2", map[string]any{"type": "end"},
		)), true},
		{"one action", diagram(items(
			"1", map[string]any{"type": "branch", "branchId": 1, "one": "2", "content": "<p>Start</p>"},
			"2", map[string]any{"type": "action", "content": "<p>Do</p>", "one": "3"},
			"3", map[string]any{"type": "end"},
		)), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := toJSON(t, tt.input)
			r := Validate(data)
			if r.Valid() != tt.wantValid {
				t.Errorf("Valid()=%v, want %v; errors=%v", r.Valid(), tt.wantValid, r.Errors)
			}
		})
	}
}

func TestValidate_TopLevelFields(t *testing.T) {
	base := items(
		"1", map[string]any{"type": "branch", "branchId": 1, "one": "2", "content": "<p>Start</p>"},
		"2", map[string]any{"type": "end"},
	)

	tests := []struct {
		name      string
		input     any
		wantValid bool
	}{
		{"missing name", map[string]any{"items": base, "type": "drakon"}, true},
		{"missing type defaults to drakon", map[string]any{"items": base, "name": "test"}, true},
		{"wrong type", map[string]any{"items": base, "type": "notdrakon"}, false},
		{"type graf", map[string]any{"items": base, "type": "graf"}, true},
		{"type free", map[string]any{"items": base, "type": "free"}, true},
		{"style as string", map[string]any{"items": base, "type": "drakon",
			"style": `{"maxWidth":150,"background":"#c0d0ff"}`}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := toJSON(t, tt.input)
			r := Validate(data)
			if r.Valid() != tt.wantValid {
				t.Errorf("Valid()=%v, want %v; errors=%v", r.Valid(), tt.wantValid, r.Errors)
			}
		})
	}
}

func TestValidate_ContentFormats(t *testing.T) {
	tests := []struct {
		name    string
		content string
	}{
		{"p tags", "<p>Do thing</p>"},
		{"bare text", "Do thing"},
		{"empty", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := diagram(items(
				"1", map[string]any{"type": "branch", "branchId": 1, "one": "2", "content": "<p>Start</p>"},
				"2", map[string]any{"type": "action", "content": tt.content, "one": "3"},
				"3", map[string]any{"type": "end"},
			))
			r := Validate(toJSON(t, d))
			if !r.Valid() {
				t.Errorf("content %q: errors=%v", tt.content, r.Errors)
			}
		})
	}

	t.Run("no content field on action", func(t *testing.T) {
		d := diagram(items(
			"1", map[string]any{"type": "branch", "branchId": 1, "one": "2", "content": "<p>Start</p>"},
			"2", map[string]any{"type": "action", "one": "3"},
			"3", map[string]any{"type": "end"},
		))
		r := Validate(toJSON(t, d))
		if !r.Valid() {
			t.Errorf("errors=%v", r.Errors)
		}
	})
}

func TestValidate_BranchID(t *testing.T) {
	tests := []struct {
		name      string
		branchID  any
		wantValid bool
	}{
		{"integer", 1, true},
		{"string", "1", true},
		{"zero", 0, true},
		{"missing", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			branch := map[string]any{"type": "branch", "one": "2", "content": "<p>Start</p>"}
			if tt.branchID != nil {
				branch["branchId"] = tt.branchID
			}
			d := diagram(items("1", branch, "2", map[string]any{"type": "end"}))
			r := Validate(toJSON(t, d))
			if r.Valid() != tt.wantValid {
				t.Errorf("branchId=%v: Valid()=%v, want %v; errors=%v",
					tt.branchID, r.Valid(), tt.wantValid, r.Errors)
			}
		})
	}

	t.Run("branchId on non-branch ignored", func(t *testing.T) {
		d := diagram(items(
			"1", map[string]any{"type": "branch", "branchId": 1, "one": "2", "content": "<p>Start</p>"},
			"2", map[string]any{"type": "action", "branchId": 99, "content": "<p>Do</p>", "one": "3"},
			"3", map[string]any{"type": "end"},
		))
		r := Validate(toJSON(t, d))
		if !r.Valid() {
			t.Errorf("errors=%v", r.Errors)
		}
	})
}

func TestValidate_EndNode(t *testing.T) {
	tests := []struct {
		name string
		end  map[string]any
	}{
		{"clean", map[string]any{"type": "end"}},
		{"with content", map[string]any{"type": "end", "content": "<p>Done</p>"}},
		{"with one", map[string]any{"type": "end", "one": "1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := diagram(items(
				"1", map[string]any{"type": "branch", "branchId": 1, "one": "2", "content": "<p>Start</p>"},
				"2", tt.end,
			))
			r := Validate(toJSON(t, d))
			if !r.Valid() {
				t.Errorf("errors=%v", r.Errors)
			}
		})
	}

	t.Run("multiple ends", func(t *testing.T) {
		d := diagram(items(
			"1", map[string]any{"type": "branch", "branchId": 1, "one": "2", "content": "<p>Start</p>"},
			"2", map[string]any{"type": "end"},
			"3", map[string]any{"type": "end"},
		))
		r := Validate(toJSON(t, d))
		if !r.Valid() {
			t.Errorf("errors=%v", r.Errors)
		}
	})
}

func TestValidate_Questions(t *testing.T) {
	tests := []struct {
		name      string
		node      map[string]any
		wantValid bool
	}{
		{"flag1=1", map[string]any{"type": "question", "content": "<p>Yes?</p>", "one": "3", "two": "3", "flag1": 1}, true},
		{"flag1=0", map[string]any{"type": "question", "content": "<p>Yes?</p>", "one": "3", "two": "3", "flag1": 0}, true},
		{"no flag1", map[string]any{"type": "question", "content": "<p>Yes?</p>", "one": "3", "two": "3"}, true},
		{"no content", map[string]any{"type": "question", "one": "3", "two": "3"}, false},
		{"no two", map[string]any{"type": "question", "content": "<p>Yes?</p>", "one": "3", "flag1": 1}, false},
		{"two to branch", map[string]any{"type": "question", "content": "<p>OK?</p>", "one": "3", "two": "1", "flag1": 1}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			its := items(
				"1", map[string]any{"type": "branch", "branchId": 1, "one": "2", "content": "<p>Start</p>"},
				"2", tt.node,
				"3", map[string]any{"type": "end"},
			)
			r := Validate(toJSON(t, diagram(its)))
			if r.Valid() != tt.wantValid {
				t.Errorf("Valid()=%v, want %v; errors=%v", r.Valid(), tt.wantValid, r.Errors)
			}
		})
	}
}

func TestValidate_Silhouette(t *testing.T) {
	t.Run("two branches", func(t *testing.T) {
		d := diagram(items(
			"1", map[string]any{"type": "branch", "branchId": 1, "one": "2", "content": "<p>First</p>"},
			"2", map[string]any{"type": "action", "content": "<p>Do A</p>", "one": "3"},
			"3", map[string]any{"type": "branch", "branchId": 2, "one": "4", "content": "<p>End</p>"},
			"4", map[string]any{"type": "end"},
		))
		r := Validate(toJSON(t, d))
		if !r.Valid() {
			t.Errorf("errors=%v", r.Errors)
		}
	})

	t.Run("cyclic jump", func(t *testing.T) {
		d := diagram(items(
			"1", map[string]any{"type": "branch", "branchId": 1, "one": "2", "content": "<p>Startup</p>"},
			"2", map[string]any{"type": "action", "content": "<p>Init</p>", "one": "3"},
			"3", map[string]any{"type": "branch", "branchId": 2, "one": "4", "content": "<p>Loop</p>"},
			"4", map[string]any{"type": "action", "content": "<p>Work</p>", "one": "5"},
			"5", map[string]any{"type": "branch", "branchId": 3, "one": "6", "content": "<p>Check</p>"},
			"6", map[string]any{"type": "question", "content": "<p>Continue?</p>", "one": "7", "two": "3", "flag1": 1},
			"7", map[string]any{"type": "branch", "branchId": 4, "one": "8", "content": "<p>Done</p>"},
			"8", map[string]any{"type": "branch", "branchId": 5, "one": "9", "content": "<p>Exit</p>"},
			"9", map[string]any{"type": "end"},
		))
		r := Validate(toJSON(t, d))
		if !r.Valid() {
			t.Errorf("errors=%v", r.Errors)
		}
	})
}

func TestValidate_Loops(t *testing.T) {
	t.Run("simple loop", func(t *testing.T) {
		d := diagram(items(
			"1", map[string]any{"type": "branch", "branchId": 1, "one": "2", "content": "<p>Start</p>"},
			"2", map[string]any{"type": "loopbegin", "content": "<p>For each</p>", "one": "3"},
			"3", map[string]any{"type": "action", "content": "<p>Process</p>", "one": "4"},
			"4", map[string]any{"type": "loopend", "one": "5"},
			"5", map[string]any{"type": "end"},
		))
		r := Validate(toJSON(t, d))
		if !r.Valid() {
			t.Errorf("errors=%v", r.Errors)
		}
	})

	t.Run("loopbegin without content", func(t *testing.T) {
		d := diagram(items(
			"1", map[string]any{"type": "branch", "branchId": 1, "one": "2", "content": "<p>Start</p>"},
			"2", map[string]any{"type": "loopbegin", "one": "3"},
			"3", map[string]any{"type": "loopend", "one": "4"},
			"4", map[string]any{"type": "end"},
		))
		r := Validate(toJSON(t, d))
		if r.Valid() {
			t.Error("expected error for loopbegin without content")
		}
	})

	t.Run("loopbegin without loopend", func(t *testing.T) {
		d := diagram(items(
			"1", map[string]any{"type": "branch", "branchId": 1, "one": "2", "content": "<p>Start</p>"},
			"2", map[string]any{"type": "loopbegin", "content": "<p>Loop</p>", "one": "3"},
			"3", map[string]any{"type": "action", "content": "<p>Do</p>", "one": "4"},
			"4", map[string]any{"type": "end"},
		))
		r := Validate(toJSON(t, d))
		if r.Valid() {
			t.Error("expected error for loopbegin without loopend")
		}
	})
}

func TestValidate_Callout(t *testing.T) {
	d := diagram(items(
		"1", map[string]any{"type": "branch", "branchId": 1, "one": "2", "content": "<p>Start</p>"},
		"2", map[string]any{"type": "end"},
		"10", map[string]any{"type": "callout", "left": 100, "top": 50, "width": 200,
			"height": 30, "px": -30, "py": 20, "zIndex": 0, "content": "<p>Note</p>"},
	))
	r := Validate(toJSON(t, d))
	if !r.Valid() {
		t.Errorf("errors=%v", r.Errors)
	}
}

func TestValidate_EdgeCases(t *testing.T) {
	t.Run("non-sequential string IDs", func(t *testing.T) {
		d := diagram(items(
			"a", map[string]any{"type": "branch", "branchId": 1, "one": "b", "content": "<p>Start</p>"},
			"b", map[string]any{"type": "action", "content": "<p>Do</p>", "one": "c"},
			"c", map[string]any{"type": "end"},
		))
		r := Validate(toJSON(t, d))
		if !r.Valid() {
			t.Errorf("errors=%v", r.Errors)
		}
	})

	t.Run("two on action tolerated", func(t *testing.T) {
		d := diagram(items(
			"1", map[string]any{"type": "branch", "branchId": 1, "one": "2", "content": "<p>Start</p>"},
			"2", map[string]any{"type": "action", "content": "<p>Do</p>", "one": "3", "two": ""},
			"3", map[string]any{"type": "end"},
		))
		r := Validate(toJSON(t, d))
		if !r.Valid() {
			t.Errorf("errors=%v", r.Errors)
		}
	})

	t.Run("bad target", func(t *testing.T) {
		d := diagram(items(
			"1", map[string]any{"type": "branch", "branchId": 1, "one": "99", "content": "<p>Start</p>"},
			"2", map[string]any{"type": "end"},
		))
		r := Validate(toJSON(t, d))
		if r.Valid() {
			t.Error("expected error for bad target")
		}
	})

	t.Run("empty JSON", func(t *testing.T) {
		r := Validate([]byte("{}"))
		if !r.Valid() {
			t.Errorf("errors=%v", r.Errors)
		}
	})

	t.Run("invalid JSON", func(t *testing.T) {
		r := Validate([]byte("not json"))
		if r.Valid() {
			t.Error("expected error for invalid JSON")
		}
	})
}

func TestValidate_RealFiles(t *testing.T) {
	dir := filepath.Join("..", "..", "charts")
	files := []string{
		"safebash.drakon",
		"ConserveD.drakon",
		"template.drakon",
		"trivial.drakon",
	}
	for _, name := range files {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(dir, name)
			data, err := os.ReadFile(p)
			if err != nil {
				t.Skipf("file not found: %s", p)
			}
			r := Validate(data)
			if !r.Valid() {
				t.Errorf("errors=%v", r.Errors)
			}
		})
	}

	// Also test Example oomd from charts
	t.Run("Example oomd.drakon", func(t *testing.T) {
		p := filepath.Join("..", "..", "charts", "Example oomd.drakon")
		data, err := os.ReadFile(p)
		if err != nil {
			t.Skipf("file not found: %s", p)
		}
		r := Validate(data)
		if !r.Valid() {
			t.Errorf("errors=%v", r.Errors)
		}
	})
}
