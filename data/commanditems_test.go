package data

import (
	"strings"
	"testing"

	"github.com/helix-bedrock/helix-data/identifier"
)

// TestReadCommandItemNames reads the names and checks that each has its namespace once.
func TestReadCommandItemNames(t *testing.T) {
	n, err := ReadCommandItemNames()
	if err != nil {
		t.Fatal(err)
	}
	for _, list := range [][]string{n.Listed, n.ListedShort, n.Split} {
		if len(list) == 0 {
			t.Error("an empty list")
		}
		for _, name := range list {
			if strings.Count(name, identifier.Prefix) != 1 {
				t.Errorf("%q has no namespace or two", name)
			}
		}
	}
	if len(n.OddData) == 0 {
		t.Error("no odd data values")
	}
}
