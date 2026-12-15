package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestWriteJSONIncludesChanges(t *testing.T) {
	d := Diff{LeftOnly: []string{"OLD"}, Changed: []Change{{Key: "MODE", Left: "a", Right: "b"}}}
	var buf bytes.Buffer
	if err := WriteJSON(&buf, d, false); err != nil {
		t.Fatal(err)
	}
	var payload struct {
		LeftOnly   []string `json:"left_only"`
		Changed    []Change `json:"changed"`
		Same       []string `json:"same"`
		HasChanges bool     `json:"has_changes"`
	}
	if err := json.Unmarshal(buf.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.HasChanges {
		t.Fatal("expected has_changes")
	}
	if len(payload.LeftOnly) != 1 || payload.LeftOnly[0] != "OLD" {
		t.Fatalf("left only = %#v", payload.LeftOnly)
	}
	if len(payload.Changed) != 1 || payload.Changed[0].Key != "MODE" {
		t.Fatalf("changed = %#v", payload.Changed)
	}
	if len(payload.Same) != 0 {
		t.Fatalf("same = %#v", payload.Same)
	}
}

func TestWriteJSONShowSame(t *testing.T) {
	d := Diff{Same: []string{"A"}}
	var buf bytes.Buffer
	if err := WriteJSON(&buf, d, true); err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Same []string `json:"same"`
	}
	if err := json.Unmarshal(buf.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Same) != 1 || payload.Same[0] != "A" {
		t.Fatalf("same = %#v", payload.Same)
	}
}
