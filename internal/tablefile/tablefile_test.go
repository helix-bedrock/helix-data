package tablefile

import (
	"strings"
	"testing"
)

// testSchema is a small file layout with one table of each part kind the
// item tables use.
var testSchema = &Schema{
	Name:    "test",
	Entries: "items",
	Specs: []Spec{
		{Name: "list", Source: "made up", Parts: []Part{{Kind: PartRecords, ID: "name", Subs: []Sub{
			{Key: "stack", Field: "stack"},
			{Key: "tags", Field: "tags", Share: true},
		}}}},
		{Name: "compost", Parts: []Part{{Key: "chances", Kind: PartRecords, ID: "item", AnyOrder: true,
			Subs: []Sub{{Key: "chance", Field: "compost"}}}}},
		{Name: "mining", Parts: []Part{{Key: "blocks", Kind: PartMap, Field: "mining", Share: true}}},
	},
}

// testDocs are dumped tables for testSchema.
var testDocs = map[string][]byte{
	"list": []byte(`[{"name":"a:apple","stack":64,"tags":["a:food","a:fruit"]},` +
		`{"name":"a:bread","stack":64,"tags":["a:food","a:fruit"]},{"name":"a:sword","stack":1}]`),
	"compost": []byte(`{"source":"dumped","other":[1,2.50],"chances":[{"item":"a:bread","chance":50},{"item":"a:apple","chance":65}]}`),
	"mining":  []byte(`{"source":"dumped","blocks":{"a:stone":{"tags":["x"]},"a:dirt":{},"a:ore":{"tags":["x"]}}}`),
}

// TestBuildRoundTrip checks that every table comes back with the same
// values, an unordered records list sorted, and that repeated list values
// are shared.
func TestBuildRoundTrip(t *testing.T) {
	out, err := Build(testSchema, testDocs)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"tags":"a:apple"`) || !strings.Contains(string(out), `"mining":"a:ore"`) {
		t.Fatalf("values not shared:\n%s", out)
	}
	tb, err := Load(testSchema, out)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range testSchema.Tables() {
		got, err := tb.Doc(n)
		if err != nil {
			t.Fatal(err)
		}
		if ok, err := testSchema.Equal(n, testDocs[n], got); err != nil || !ok {
			t.Fatalf("%s: %s, %v", n, got, err)
		}
	}
	if got, _ := tb.Doc("compost"); !strings.Contains(string(got), `"other":[1,2.50]`) {
		t.Fatalf("number text not kept: %s", got)
	}
}

// TestBuildRejects checks that Build refuses tables it could not give
// back the same: an unsorted list, an unsorted ordered records list, and
// a string in a shared field.
func TestBuildRejects(t *testing.T) {
	b := &builder{schema: testSchema, fields: map[string]map[string]string{}, states: map[string]map[string]string{}}
	if err := b.addList("solid", []any{"minecraft:b", "minecraft:a"}, "true"); err == nil {
		t.Fatal("unsorted list accepted")
	}
	bad := map[string][]byte{"compost": testDocs["compost"], "mining": testDocs["mining"]}
	bad["list"] = []byte(`[{"name":"b","stack":1},{"name":"a","stack":1}]`)
	if _, err := Build(testSchema, bad); err == nil {
		t.Fatal("unsorted records accepted")
	}
	bad["list"] = []byte(`[{"name":"a","stack":1,"tags":"x"}]`)
	if _, err := Build(testSchema, bad); err == nil {
		t.Fatal("string in a shared field accepted")
	}
}
