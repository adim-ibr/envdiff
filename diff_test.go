package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseEnv(t *testing.T) {
	input := `# captured profile

export LANG=en_US.UTF-8
EDITOR="vim"
PAGER='less'
LANG=C.UTF-8
`
	got, err := ParseEnv(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseEnv() error = %v", err)
	}
	want := map[string]string{"LANG": "C.UTF-8", "EDITOR": "vim", "PAGER": "less"}
	for key, value := range want {
		if got[key] != value {
			t.Errorf("%s = %q, want %q", key, got[key], value)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("len(got) = %d, want %d", len(got), len(want))
	}
}

func TestParseEnvRejectsMalformedLine(t *testing.T) {
	_, err := ParseEnv(strings.NewReader("NO_EQUALS\n"))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCompute(t *testing.T) {
	left := map[string]string{"A": "1", "B": "2", "C": "3"}
	right := map[string]string{"A": "1", "B": "9", "D": "4"}
	d := Compute(left, right)
	if len(d.LeftOnly) != 1 || d.LeftOnly[0] != "C" {
		t.Fatalf("left only = %#v", d.LeftOnly)
	}
	if len(d.RightOnly) != 1 || d.RightOnly[0] != "D" {
		t.Fatalf("right only = %#v", d.RightOnly)
	}
	if len(d.Changed) != 1 || d.Changed[0].Key != "B" || d.Changed[0].Left != "2" || d.Changed[0].Right != "9" {
		t.Fatalf("changed = %#v", d.Changed)
	}
	if len(d.Same) != 1 || d.Same[0] != "A" {
		t.Fatalf("same = %#v", d.Same)
	}
	if !d.HasChanges() {
		t.Fatal("expected changes")
	}
}

func TestWriteText(t *testing.T) {
	d := Diff{LeftOnly: []string{"OLD"}, Changed: []Change{{Key: "MODE", Left: "a", Right: "b"}}}
	var buf bytes.Buffer
	WriteText(&buf, d, false)
	text := buf.String()
	if !strings.Contains(text, "- OLD") || !strings.Contains(text, "~ MODE: a -> b") {
		t.Fatalf("unexpected output: %s", text)
	}
}

func TestRunComparesFiles(t *testing.T) {
	dir := t.TempDir()
	left := filepath.Join(dir, "left.env")
	right := filepath.Join(dir, "right.env")
	if err := os.WriteFile(left, []byte("A=1\nB=2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(right, []byte("A=1\nB=3\nC=4\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	code := run([]string{"--left", left, "--right", right}, &out, &errOut)
	if code != 1 {
		t.Fatalf("run() = %d, want 1; stderr=%s", code, errOut.String())
	}
	text := out.String()
	if !strings.Contains(text, "~ B: 2 -> 3") || !strings.Contains(text, "+ C") {
		t.Fatalf("unexpected output: %s", text)
	}
}

func TestRunRequiresBothFiles(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"--left", "a.env"}, &out, &errOut)
	if code != 2 {
		t.Fatalf("run() = %d, want 2", code)
	}
}
