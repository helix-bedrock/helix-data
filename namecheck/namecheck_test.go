package namecheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// source is a file with raw names, one per line that ends in "raw", and with literals that are fine.
const source = `package a

import ("errors"; "flag"; "net"; "runtime")

type kind int

const named = "minecraft:named"
const one kind = 1

type tagged struct { F string ` + "`json:\"field\"`" + ` }

var plain = "word"

var kindNames = map[kind]string{one: "one"}

func (k kind) String() string { switch k { case one: return "one" }; return "" }

func f(m map[string]int, s string) error {
	_ = m["minecraft:stone"] // raw
	if s == "count" { // raw
		return errors.New("oops")
	}
	_ = flag.String("out", "", "where to")
	_, _ = net.Listen("tcp", s)
	switch runtime.GOOS {
	case "linux":
		g("windows") // raw
	}
	return nil
}
`

// write puts a file into dir.
func write(t *testing.T, dir, name, text string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestScan checks that exactly the lines marked raw are found.
func TestScan(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a.go", source)
	write(t, dir, "a_test.go", "package a\nvar x = \"minecraft:dirt\"\n")
	got, err := Scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]bool{}
	for i, l := range strings.Split(source, "\n") {
		if strings.HasSuffix(l, "// raw") {
			want[i+1] = true
		}
	}
	for _, l := range got {
		if !want[l.Line] {
			t.Errorf("found %s", l)
		}
		delete(want, l.Line)
	}
	for line := range want {
		t.Errorf("line %d not found", line)
	}
}

// TestCheck checks that debt may stay or shrink, that more than it fails, and that a line nobody
// needs is reported.
func TestCheck(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "a.go", source)
	for text, want := range map[string]int{"": 1, ". 2": 1, "# old\n. 3": 0, ". 4 # was more": 0, ". 3\ngone 1": 1} {
		got, err := Check(dir, write(t, t.TempDir(), "debt.txt", text))
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != want {
			t.Errorf("debt %q: %d reports, want %d: %v", text, len(got), want, got)
		}
	}
	if _, err := Check(dir, write(t, t.TempDir(), "debt.txt", "a b")); err == nil {
		t.Error("a bad line was taken")
	}
}
