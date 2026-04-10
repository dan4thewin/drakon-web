// Package drakon validates .drakon diagram files.
//
// Validation rules are derived from drakon_canvas.js source analysis
// (buildDiagramModel, buildVisuals, findStartNode, connectBack, markLoopBody).
// See DRAKON-FORMAT.md for the full specification.
package drakon

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ValidTopTypes are the diagram types accepted by buildVisuals.
var ValidTopTypes = map[string]bool{
	"drakon": true,
	"graf":   true,
	"free":   true,
}

// ValidNodeTypes are the node types handled by nodeFromItem.
var ValidNodeTypes = map[string]bool{
	"branch": true, "action": true, "question": true, "end": true,
	"loopbegin": true, "loopend": true,
	"callout": true, "comment": true,
	"select": true, "case": true, "address": true, "insertion": true,
	"parbegin": true, "parend": true,
}

// Diagram is the top-level structure of a .drakon file.
type Diagram struct {
	Items       map[string]Node `json:"items"`
	Type        string          `json:"type"`
	Name        string          `json:"name"`
	Params      string          `json:"params"`
	Description string          `json:"description"`
	Style       string          `json:"style"`
	ID          string          `json:"id"`
}

// Node represents a single item in a .drakon diagram.
type Node struct {
	Type    string `json:"type"`
	Content string `json:"content"`
	One     string `json:"one"`
	Two     string `json:"two"`

	BranchID any    `json:"branchId"`
	Flag1    int    `json:"flag1"`
	Style    string `json:"style"`

	// Callout positioning
	Left   float64 `json:"left"`
	Top    float64 `json:"top"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Px     float64 `json:"px"`
	Py     float64 `json:"py"`
	ZIndex float64 `json:"zIndex"`
}

// Result holds the outcome of a validation.
type Result struct {
	Errors   []string
	Warnings []string
}

// Valid returns true if there are no errors.
func (r *Result) Valid() bool { return len(r.Errors) == 0 }

func (r *Result) addError(format string, args ...any) {
	r.Errors = append(r.Errors, fmt.Sprintf(format, args...))
}

// Validate checks a .drakon JSON byte slice for structural correctness.
// It returns a Result with any errors or warnings found.
func Validate(data []byte) *Result {
	r := &Result{}

	var d Diagram
	if err := json.Unmarshal(data, &d); err != nil {
		r.addError("invalid JSON: %v", err)
		return r
	}

	topType := d.Type
	if topType == "" {
		topType = "drakon"
	}
	if !ValidTopTypes[topType] {
		r.addError("top-level type must be one of %v, got %q", validTypeList(), topType)
	}

	if d.Items == nil {
		// Empty items is valid — editor creates a default branch + end.
		return r
	}

	ids := make(map[string]bool, len(d.Items))
	for id := range d.Items {
		ids[id] = true
	}

	for id, node := range d.Items {
		if node.Type == "" {
			r.addError("node %s: missing type", id)
			continue
		}
		if !ValidNodeTypes[node.Type] {
			r.addError("node %s: invalid type %q", id, node.Type)
			continue
		}

		// Callouts are free-floating, skip graph checks.
		if node.Type == "callout" {
			continue
		}

		// Questions require content (findStartNode throws).
		if node.Type == "question" && strings.TrimSpace(node.Content) == "" {
			r.addError("node %s: question must have content", id)
		}

		// Questions require two (connectBack crashes).
		if node.Type == "question" && node.Two == "" {
			r.addError("node %s: question must have 'two' field", id)
		}

		// Loopbegin requires content (findStartNode throws).
		if node.Type == "loopbegin" && strings.TrimSpace(node.Content) == "" {
			r.addError("node %s: loopbegin must have content", id)
		}

		// Select requires content (findStartNode throws).
		if node.Type == "select" && strings.TrimSpace(node.Content) == "" {
			r.addError("node %s: select must have content", id)
		}

		// Validate targets exist.
		if node.One != "" && !ids[node.One] {
			r.addError("node %s (%s): 'one' target %q does not exist", id, node.Type, node.One)
		}
		if node.Two != "" && !ids[node.Two] {
			r.addError("node %s (%s): 'two' target %q does not exist", id, node.Type, node.Two)
		}
	}

	// Loopbegin/loopend pairing.
	for id, node := range d.Items {
		if node.Type != "loopbegin" {
			continue
		}
		if !hasMatchingLoopend(d.Items, id) {
			r.addError("node %s: loopbegin without matching loopend", id)
		}
	}

	return r
}

// hasMatchingLoopend walks the one-chain from a loopbegin,
// skipping nested loops, looking for a loopend.
func hasMatchingLoopend(items map[string]Node, startID string) bool {
	node := items[startID]
	nextID := node.One
	visited := map[string]bool{startID: true}

	for nextID != "" && !visited[nextID] {
		visited[nextID] = true
		next, ok := items[nextID]
		if !ok {
			return false
		}
		if next.Type == "loopend" {
			return true
		}
		if next.Type == "loopbegin" {
			// Skip nested loop body.
			nextID = skipNestedLoop(items, nextID)
			continue
		}
		nextID = next.One
	}
	return false
}

// skipNestedLoop walks from a nested loopbegin to its loopend,
// returning the node after the loopend.
func skipNestedLoop(items map[string]Node, loopbeginID string) string {
	node := items[loopbeginID]
	innerID := node.One
	visited := map[string]bool{loopbeginID: true}

	for innerID != "" && !visited[innerID] {
		visited[innerID] = true
		inner, ok := items[innerID]
		if !ok {
			return ""
		}
		if inner.Type == "loopend" {
			return inner.One
		}
		innerID = inner.One
	}
	return ""
}

func validTypeList() string {
	types := make([]string, 0, len(ValidTopTypes))
	for t := range ValidTopTypes {
		types = append(types, t)
	}
	return strings.Join(types, ", ")
}
