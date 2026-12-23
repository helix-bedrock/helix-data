package identifier

import "testing"

func TestIdentifier(t *testing.T) {
	for _, c := range []struct {
		in, full, short string
		vanilla         bool
	}{
		{"stone", "minecraft:stone", "stone", false},
		{"minecraft:stone", "minecraft:stone", "stone", true},
		{"my:stone", "my:stone", "my:stone", false},
		{"", "minecraft:", "", false},
	} {
		if got := Full(c.in); got != c.full {
			t.Errorf("Full(%q) = %q", c.in, got)
		}
		if got := Short(c.in); got != c.short {
			t.Errorf("Short(%q) = %q", c.in, got)
		}
		if got := Vanilla(c.in); got != c.vanilla {
			t.Errorf("Vanilla(%q) = %v", c.in, got)
		}
	}
}
