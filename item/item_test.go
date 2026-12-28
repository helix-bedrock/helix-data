package item

import (
	"bytes"
	"strings"
	"testing"
)

func TestFromLogRoundTrip(t *testing.T) {
	log := `[INFO] other line
[2026 INFO] [Scripting] HELIXDUMP-ITEM {"name":"minecraft:stone","maxStack":64,"tags":["a"],"components":["b"]}
[2026 INFO] [Scripting] HELIXDUMP-ITEM {"name":"minecraft:bed","maxStack":1}
`
	items, err := FromLog(strings.NewReader(log))
	if err != nil {
		t.Fatal(err)
	}
	// The pinned items are added: the written book and the two hidden spawn eggs.
	if len(items) != 5 || items[4].Name != "minecraft:written_book" || items[4].MaxStack != 16 || items[1].Name != "minecraft:bed" || items[3].MaxStack != 64 || !items[2].Hidden {
		t.Fatalf("got %+v", items)
	}
	var buf bytes.Buffer
	if err := WriteJSON(&buf, items); err != nil {
		t.Fatal(err)
	}
	back, err := ReadJSON(&buf)
	if err != nil || len(back) != 5 || back[0].Name != items[0].Name || back[3].Tags[0] != "a" || back[3].Components[0] != "b" {
		t.Fatalf("round trip: %+v, %v", back, err)
	}
}

func TestFromLogRejects(t *testing.T) {
	for _, log := range []string{
		"",
		`HELIXDUMP-ITEM {"name":"minecraft:a","maxStack":0}`,
		`HELIXDUMP-ITEM {"name":"","maxStack":1}`,
		"HELIXDUMP-ITEM {\"name\":\"minecraft:a\",\"maxStack\":1}\nHELIXDUMP-ITEM {\"name\":\"minecraft:a\",\"maxStack\":1}",
		`HELIXDUMP-ITEM {broken`,
	} {
		if _, err := FromLog(strings.NewReader(log)); err == nil {
			t.Errorf("%q: no error", log)
		}
	}
}
