package blocktable

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
)

// Keys of a block's entry in blocks.json that are not fields.
const (
	// keyProfile names the profile whose fields the block takes.
	keyProfile = "profile"
	// keyStates holds the block's per-state values.
	keyStates = "states"
)

// null is the field value that says "absent": the block has no value for
// the field, even though the field has a default or the block's profile
// sets it.
var null = []byte("null")

// fileDoc is blocks.json as it is stored.
type fileDoc struct {
	// Sources is each table's provenance text, by table name.
	Sources map[string]string `json:"sources"`
	// Tables holds, by table name, the keys of a table's document that are
	// not per block (such as the material list), as they were dumped.
	Tables map[string]map[string]json.RawMessage `json:"tables"`
	// Defaults is the value of a field for every block that does not set
	// it, by field name.
	Defaults map[string]json.RawMessage `json:"defaults"`
	// Profiles are shared sets of field values, by profile name.
	Profiles map[string]map[string]json.RawMessage `json:"profiles"`
	// Shared are per-state values more than one block has, by field then
	// name. A block's "states" value that is a string names one of them.
	Shared map[string]map[string]json.RawMessage `json:"shared"`
	// Blocks is each block's entry by block name: its fields, keyProfile
	// and keyStates.
	Blocks map[string]map[string]json.RawMessage `json:"blocks"`
}

// entry is one block of blocks.json.
type entry struct {
	// profile is the name of the profile the block takes, or "".
	profile string
	// fields are the block's own field values; null means absent.
	fields map[string]json.RawMessage
	// states are the block's per-state values by field.
	states map[string]json.RawMessage
}

// Table is blocks.json loaded. It is read only once loaded, so any
// goroutine may call its methods at any time.
type Table struct {
	// doc is the stored file, less the block entries.
	doc fileDoc
	// blocks are the block entries by block name.
	blocks map[string]entry
	// names are the block names, sorted.
	names []string
}

// Load reads blocks.json.
func Load(raw []byte) (*Table, error) {
	var d fileDoc
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, fmt.Errorf("blocktable: decode: %w", err)
	}
	t := &Table{doc: d, blocks: make(map[string]entry, len(d.Blocks))}
	for name, fields := range d.Blocks {
		e := entry{fields: make(map[string]json.RawMessage, len(fields))}
		for k, v := range fields {
			switch k {
			case keyProfile:
				if err := json.Unmarshal(v, &e.profile); err != nil {
					return nil, fmt.Errorf("blocktable: %s: profile: %w", name, err)
				}
				if _, ok := d.Profiles[e.profile]; !ok {
					return nil, fmt.Errorf("blocktable: %s: no profile %q", name, e.profile)
				}
			case keyStates:
				if err := json.Unmarshal(v, &e.states); err != nil {
					return nil, fmt.Errorf("blocktable: %s: states: %w", name, err)
				}
				for f, sv := range e.states {
					var ref string
					if len(sv) == 0 || sv[0] != '"' {
						continue
					}
					if err := json.Unmarshal(sv, &ref); err != nil {
						return nil, fmt.Errorf("blocktable: %s: states: %s: %w", name, f, err)
					}
					shared, ok := d.Shared[f][ref]
					if !ok {
						return nil, fmt.Errorf("blocktable: %s: no shared %s %q", name, f, ref)
					}
					e.states[f] = shared
				}
			default:
				e.fields[k] = v
			}
		}
		t.blocks[name] = e
		t.names = append(t.names, name)
	}
	slices.Sort(t.names)
	t.doc.Blocks = nil
	return t, nil
}

// Tables returns the names of the tables blocks.json holds, such as
// "support" or "block_properties".
func Tables() []string {
	s := specs()
	out := make([]string, len(s))
	for i, ts := range s {
		out[i] = ts.name
	}
	return out
}

// Blocks returns every block name in the table, sorted.
func (t *Table) Blocks() []string { return slices.Clone(t.names) }

// value returns a block's value of field, and whether it has one. A value
// under "states" wins when rule allows it, then the block's own field, its
// profile's, then the field's default.
func (t *Table) value(name, field string, rule stateRule) (json.RawMessage, bool) {
	e, ok := t.blocks[name]
	if !ok {
		return nil, false
	}
	if rule != stateNever {
		if v, ok := e.states[field]; ok {
			return v, true
		}
		if rule == stateAlways {
			return nil, false
		}
	}
	if v, ok := e.fields[field]; ok {
		return v, !bytes.Equal(v, null)
	}
	if e.profile != "" {
		if v, ok := t.doc.Profiles[e.profile][field]; ok {
			return v, !bytes.Equal(v, null)
		}
	}
	v, ok := t.doc.Defaults[field]
	return v, ok
}

// listed returns the blocks whose value of field is want, sorted.
func (t *Table) listed(field string, want []byte) []string {
	out := []string{}
	for _, n := range t.names {
		if v, ok := t.value(n, field, stateNever); ok && bytes.Equal(v, want) {
			out = append(out, n)
		}
	}
	return out
}

// expand rebuilds one part of a table's document.
func (t *Table) expand(p part) (any, error) {
	switch p.kind {
	case partMap:
		m := map[string]json.RawMessage{}
		for _, n := range t.names {
			if v, ok := t.value(n, p.field, p.states); ok {
				m[n] = v
			}
		}
		return m, nil
	case partSplit:
		m := map[string]map[string]json.RawMessage{}
		for _, n := range t.names {
			o := map[string]json.RawMessage{}
			for _, s := range p.subs {
				if v, ok := t.value(n, s.field, s.states); ok {
					o[s.key] = v
				}
			}
			if len(o) > 0 {
				m[n] = o
			}
		}
		return m, nil
	case partList:
		return t.listed(p.field, []byte("true")), nil
	case partEnum, partEnumMap:
		m := map[string][]string{}
		for _, k := range p.keys {
			m[k] = []string{}
		}
		for _, n := range t.names {
			v, ok := t.value(n, p.field, stateNever)
			if !ok {
				continue
			}
			var s string
			if err := json.Unmarshal(v, &s); err != nil {
				return nil, fmt.Errorf("%s: %s: %w", n, p.field, err)
			}
			if _, known := m[s]; !known && p.kind == partEnum {
				return nil, fmt.Errorf("%s: %s: unknown value %q", n, p.field, s)
			}
			m[s] = append(m[s], n)
		}
		return m, nil
	}
	return nil, fmt.Errorf("unknown part kind %d", p.kind)
}

// root reports whether the part is the table's whole document.
func (p part) root() bool { return p.key == "" && p.kind != partEnum }

// spec returns the spec of the named table.
func spec(name string) (tableSpec, bool) {
	for _, s := range specs() {
		if s.name == name {
			return s, true
		}
	}
	return tableSpec{}, false
}

// Doc returns the named table's document as JSON, with the same keys and
// values as the file it was dumped to (the order of keys in an object may
// differ; lists of block names are sorted, as dumped).
func (t *Table) Doc(name string) ([]byte, error) {
	s, ok := spec(name)
	if !ok {
		return nil, fmt.Errorf("blocktable: no table %q", name)
	}
	doc := map[string]any{}
	for k, v := range t.doc.Tables[name] {
		doc[k] = v
	}
	if src, ok := t.doc.Sources[name]; ok {
		doc["source"] = src
	}
	for _, p := range s.parts {
		v, err := t.expand(p)
		if err != nil {
			return nil, fmt.Errorf("blocktable: %s: %w", name, err)
		}
		if p.root() {
			return marshal(v)
		}
		if p.kind == partEnum {
			m, _ := v.(map[string][]string)
			for k, l := range m {
				doc[k] = l
			}
			continue
		}
		doc[p.key] = v
	}
	return marshal(doc)
}

// Decode decodes the named table's document (see [Table.Doc]) into v,
// as encoding/json would decode the dumped file.
func (t *Table) Decode(name string, v any) error {
	raw, err := t.Doc(name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("blocktable: decode %s: %w", name, err)
	}
	return nil
}

// marshal encodes v as JSON.
func marshal(v any) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("blocktable: encode: %w", err)
	}
	return b, nil
}
