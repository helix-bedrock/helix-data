// Package tablefile is the format shared by helix-data's merged table files
// (blocks.json, items.json): every table dumped out of BDS keyed by entry
// (a block or item name) instead of by table, with per-field defaults,
// shared profiles of fields, shared values and per entry only the fields
// that differ. A [Schema] says which tables a file holds and how each
// table's document maps onto entry fields; [Build] writes a file from the
// dumped tables and [Load] reads it, giving each table back in its dumped
// shape through [Table.Doc].
//
// The package uses only the standard library, so the world generator can
// read these files without the rest of helix-data's dependencies.
package tablefile

import "slices"

// PartKind is how one part of a table's document maps onto entry fields.
type PartKind uint8

const (
	// PartMap is an object keyed by entry name whose value is one field.
	PartMap PartKind = iota
	// PartSplit is an object keyed by entry name whose value is an object;
	// each of its keys is a field of its own (Subs).
	PartSplit
	// PartList is a list of entry names; each listed entry has the field
	// set to true.
	PartList
	// PartEnum is one list of entry names under each of Keys; a listed
	// entry has the field set to the key it is listed under.
	PartEnum
	// PartEnumMap is an object of entry name lists keyed by value; a
	// listed entry has the field set to that key.
	PartEnumMap
	// PartRecords is a list of objects, each naming its entry under ID;
	// each other key is a field of its own (Subs). The list comes back
	// sorted by name.
	PartRecords
)

// StateRule says where a value goes in an entry.
type StateRule uint8

const (
	// StateNever keeps the value among the entry's fields.
	StateNever StateRule = iota
	// StateAlways puts the value under the entry's "states": it is a list
	// of per-state values.
	StateAlways
	// StateIfArray puts the value under "states" when it is an array (one
	// value per state in block_states.nbt order), else among the fields.
	StateIfArray
)

// Sub is one key of a split or records part's per-entry object.
type Sub struct {
	// Key is the key in the table's per-entry object.
	Key string
	// Field is the field name in the merged file.
	Field string
	// States says whether the value goes under "states".
	States StateRule
	// Share lets entries with the same value of the field name it once
	// under "shared". The field's values must be lists or objects.
	Share bool
}

// Part is one key of a table's document that holds per-entry values.
type Part struct {
	// Key is the key in the table's document, or "" when the document
	// itself is the object or list.
	Key string
	// Kind is how the part maps onto fields.
	Kind PartKind
	// Field is the field the part sets (every kind but PartSplit and
	// PartRecords).
	Field string
	// Subs are the keys of a PartSplit's or PartRecords' per-entry objects.
	Subs []Sub
	// Keys are a PartEnum's list keys, in the document's order.
	Keys []string
	// States says whether a PartMap's value goes under "states".
	States StateRule
	// Share is Sub.Share for a PartMap's field.
	Share bool
	// ID is the key of a PartRecords object that names its entry.
	ID string
	// AnyOrder says a PartRecords list's dumped order means nothing: it
	// may come unsorted and is compared sorted by name.
	AnyOrder bool
}

// Spec is one dumped table: its name (the file it was dumped to, without
// ".json") and the parts of it that hold per-entry values. Any other key
// of the document but "source" is kept as it is under "tables".
type Spec struct {
	// Name is the table's name.
	Name string
	// Source is the table's provenance when its document holds none (a
	// document that is one list or object); "" when the document has a
	// "source" key of its own.
	Source string
	// Parts are the document's per-entry parts.
	Parts []Part
}

// Schema is one merged file's layout.
type Schema struct {
	// Name prefixes every error, such as "blocktable".
	Name string
	// Entries is the key of the per-entry section, such as "blocks".
	Entries string
	// Specs are the tables the file holds, in the order their fields are
	// written.
	Specs []Spec
	// ProfileFields are the fields shared profiles group, in the order
	// they are written; none for no profiles.
	ProfileFields []string
}

// Tables returns the names of the tables the schema holds, in order.
func (s *Schema) Tables() []string {
	out := make([]string, len(s.Specs))
	for i, ts := range s.Specs {
		out[i] = ts.Name
	}
	return out
}

// spec returns the spec of the named table.
func (s *Schema) spec(name string) (Spec, bool) {
	i := slices.IndexFunc(s.Specs, func(ts Spec) bool { return ts.Name == name })
	if i < 0 {
		return Spec{}, false
	}
	return s.Specs[i], true
}

// shareFields returns the fields whose values may be shared, in the order
// the specs name them.
func (s *Schema) shareFields() []string {
	var out []string
	for _, ts := range s.Specs {
		for _, p := range ts.Parts {
			if p.Share && !slices.Contains(out, p.Field) {
				out = append(out, p.Field)
			}
			for _, sb := range p.Subs {
				if sb.Share && !slices.Contains(out, sb.Field) {
					out = append(out, sb.Field)
				}
			}
		}
	}
	return out
}

// root reports whether the part is the table's whole document.
func (p Part) root() bool { return p.Key == "" && p.Kind != PartEnum }
