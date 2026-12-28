package worldgentable

import (
	"bytes"
	"testing"

	files "github.com/helix-bedrock/helix-data/data/files"
)

// TestRebuild checks that building worldgen.json again from the tables it gives
// back writes the same file, byte for byte: no table loses or changes a
// value on the way, and the format is stable.
func TestRebuild(t *testing.T) {
	raw, err := files.Files().ReadFile(File)
	if err != nil {
		t.Fatal(err)
	}
	tb, err := Load(raw)
	if err != nil {
		t.Fatal(err)
	}
	docs := map[string][]byte{}
	for _, n := range Tables() {
		if docs[n], err = tb.Doc(n); err != nil {
			t.Fatal(err)
		}
	}
	out, err := Build(docs)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out, raw) {
		t.Fatal("rebuilt " + File + " differs from the embedded one")
	}
}
