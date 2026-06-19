package main

import (
	"encoding/json"
	"fmt"
	"io"
	"sort"
)

// Change describes a key whose value differs between two files.
type Change struct {
	Key   string `json:"key"`
	Left  string `json:"left"`
	Right string `json:"right"`
}

// Diff groups the keys found while comparing two environment maps.
type Diff struct {
	LeftOnly  []string `json:"left_only"`
	RightOnly []string `json:"right_only"`
	Changed   []Change `json:"changed"`
	Same      []string `json:"same,omitempty"`
}

// HasChanges reports whether any key was added, removed, or changed.
func (d Diff) HasChanges() bool {
	return len(d.LeftOnly) > 0 || len(d.RightOnly) > 0 || len(d.Changed) > 0
}

// Compute compares left and right and returns sorted groups.
func Compute(left, right map[string]string) Diff {
	var d Diff
	for key, leftValue := range left {
		rightValue, ok := right[key]
		if !ok {
			d.LeftOnly = append(d.LeftOnly, key)
			continue
		}
		if leftValue == rightValue {
			d.Same = append(d.Same, key)
			continue
		}
		d.Changed = append(d.Changed, Change{Key: key, Left: leftValue, Right: rightValue})
	}
	for key := range right {
		if _, ok := left[key]; !ok {
			d.RightOnly = append(d.RightOnly, key)
		}
	}
	sort.Strings(d.LeftOnly)
	sort.Strings(d.RightOnly)
	sort.Strings(d.Same)
	sort.Slice(d.Changed, func(i, j int) bool { return d.Changed[i].Key < d.Changed[j].Key })
	return d
}

// WriteText writes a compact human-readable report.
func WriteText(w io.Writer, d Diff, showSame bool) {
	for _, key := range d.LeftOnly {
		fmt.Fprintf(w, "- %s\n", key)
	}
	for _, key := range d.RightOnly {
		fmt.Fprintf(w, "+ %s\n", key)
	}
	for _, change := range d.Changed {
		fmt.Fprintf(w, "~ %s: %s -> %s\n", change.Key, change.Left, change.Right)
	}
	if showSame {
		for _, key := range d.Same {
			fmt.Fprintf(w, "= %s\n", key)
		}
	}
	if !d.HasChanges() && !showSame {
		fmt.Fprintln(w, "no differences")
	}
}

// WriteJSON writes the diff as indented JSON.
func WriteJSON(w io.Writer, d Diff, showSame bool) error {
	payload := struct {
		LeftOnly   []string `json:"left_only"`
		RightOnly  []string `json:"right_only"`
		Changed    []Change `json:"changed"`
		Same       []string `json:"same,omitempty"`
		HasChanges bool     `json:"has_changes"`
	}{
		LeftOnly:   d.LeftOnly,
		RightOnly:  d.RightOnly,
		Changed:    d.Changed,
		HasChanges: d.HasChanges(),
	}
	if showSame {
		payload.Same = d.Same
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(payload)
}
