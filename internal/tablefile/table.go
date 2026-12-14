package tablefile

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
)

// Keys of a merged file and of its entries.
const (
	// keySources is the section of each table's provenance text.
	keySources = "sources"
	// keyTables is the section of the tables' keys that are not per entry.
	keyTables = "tables"
	// keyDefaults is the section of each field's default value.
	keyDefaults = "defaults"
	// keyProfiles is the section of shared field sets.
	keyProfiles = "profiles"
	// keyShared is the section of shared values, by field then name.
	keyShared = "shared"
	// keyProfile names the profile whose fields an entry takes.
	keyProfile = "profile"
	// keyStates holds an entry's per-state values.
	keyStates = "states"
)

// null is the field value that says "absent": the entry has no value for
// the field, even though the field has a default or the entry's profile
// sets it.
var null = []byte("null")

// fileDoc is a merged file as it is stored, less its entries.
type fileDoc struct {
	// Sources is each table's provenance text, by table name.
	Sources map[string]string
	// Tables holds, by table name, the keys of a table's document that are
	// not per entry (such as the material list), as they were dumped.
	Tables map[string]map[string]json.RawMessage
	// Defaults is the value of a field for every entry that does not set
	// it, by field name.
	Defaults map[string]json.RawMessage
	// Profiles are shared sets of field values, by profile name.
	Profiles map[string]map[string]json.RawMessage
	// Shared are values more than one entry has, by field then name. An
	// entry's "states" value, or its value of a shared field, that is a
	// string names one of them.
	Shared map[string]map[string]json.RawMessage
}

// entry is one entry of a merged file.
type entry struct {
	// profile is the name of the profile the entry takes, or "".
	profile string
	// fields are the entry's own field values; null means absent.
	fields map[string]json.RawMessage
	// states are the entry's per-state values by field.
	states map[string]json.RawMessage
}

// Table is a merged file loaded. It is read only once loaded, so any
// goroutine may call its methods at any time.
type Table struct {
	// schema is the file's layout.
	schema *Schema
	// doc is the stored file, less the entries.
	doc fileDoc
	// entries are the entries by name.
	entries map[string]entry
	// names are the entry names, sorted.
	names []string
}

// section decodes the named section of a file into v; a missing section
// leaves v as it is.
func section(top map[string]json.RawMessage, key string, v any) error {
	raw, ok := top[key]
	if !ok {
		return nil
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}
	return nil
}

// resolve returns v, or the shared value of field it names when v is a
// string.
func (d *fileDoc) resolve(field string, v json.RawMessage) (json.RawMessage, error) {
	if len(v) == 0 || v[0] != '"' {
		return v, nil
	}
	var ref string
	if err := json.Unmarshal(v, &ref); err != nil {
		return nil, fmt.Errorf("%s: %w", field, err)
	}
	shared, ok := d.Shared[field][ref]
	if !ok {
		return nil, fmt.Errorf("no shared %s %q", field, ref)
	}
	return shared, nil
}

// Load reads a merged file laid out as s says.
func Load(s *Schema, raw []byte) (*Table, error) {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		return nil, fmt.Errorf("%s: decode: %w", s.Name, err)
	}
	var d fileDoc
	var entries map[string]map[string]json.RawMessage
	for _, sec := range []struct {
		key string
		v   any
	}{
		{keySources, &d.Sources}, {keyTables, &d.Tables}, {keyDefaults, &d.Defaults},
		{keyProfiles, &d.Profiles}, {keyShared, &d.Shared}, {s.Entries, &entries},
	} {
		if err := section(top, sec.key, sec.v); err != nil {
			return nil, fmt.Errorf("%s: decode %w", s.Name, err)
		}
	}
	share := s.shareFields()
	t := &Table{schema: s, doc: d, entries: make(map[string]entry, len(entries))}
	for name, fields := range entries {
		e := entry{fields: make(map[string]json.RawMessage, len(fields))}
		for k, v := range fields {
			switch k {
			case keyProfile:
				if err := json.Unmarshal(v, &e.profile); err != nil {
					return nil, fmt.Errorf("%s: %s: profile: %w", s.Name, name, err)
				}
				if _, ok := d.Profiles[e.profile]; !ok {
					return nil, fmt.Errorf("%s: %s: no profile %q", s.Name, name, e.profile)
				}
			case keyStates:
				if err := json.Unmarshal(v, &e.states); err != nil {
					return nil, fmt.Errorf("%s: %s: states: %w", s.Name, name, err)
				}
				for f, sv := range e.states {
					r, err := d.resolve(f, sv)
					if err != nil {
						return nil, fmt.Errorf("%s: %s: states: %w", s.Name, name, err)
					}
					e.states[f] = r
				}
			default:
				if slices.Contains(share, k) {
					r, err := d.resolve(k, v)
					if err != nil {
						return nil, fmt.Errorf("%s: %s: %w", s.Name, name, err)
					}
					v = r
				}
				e.fields[k] = v
			}
		}
		t.entries[name] = e
		t.names = append(t.names, name)
	}
	slices.Sort(t.names)
	return t, nil
}

// Names returns every entry name in the table, sorted.
func (t *Table) Names() []string { return slices.Clone(t.names) }

// value returns an entry's value of field, and whether it has one. A value
// under "states" wins when rule allows it, then the entry's own field, its
// profile's, then the field's default.
func (t *Table) value(name, field string, rule StateRule) (json.RawMessage, bool) {
	e, ok := t.entries[name]
	if !ok {
		return nil, false
	}
	if rule != StateNever {
		if v, ok := e.states[field]; ok {
			return v, true
		}
		if rule == StateAlways {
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

// listed returns the entries whose value of field is want, sorted.
func (t *Table) listed(field string, want []byte) []string {
	out := []string{}
	for _, n := range t.names {
		if v, ok := t.value(n, field, StateNever); ok && bytes.Equal(v, want) {
			out = append(out, n)
		}
	}
	return out
}

// object returns an entry's values of subs keyed by their keys, nil when
// it has none.
func (t *Table) object(name string, subs []Sub) map[string]json.RawMessage {
	var o map[string]json.RawMessage
	for _, s := range subs {
		if v, ok := t.value(name, s.Field, s.States); ok {
			if o == nil {
				o = map[string]json.RawMessage{}
			}
			o[s.Key] = v
		}
	}
	return o
}

// expand rebuilds one part of a table's document.
func (t *Table) expand(p Part) (any, error) {
	switch p.Kind {
	case PartMap:
		m := map[string]json.RawMessage{}
		for _, n := range t.names {
			if v, ok := t.value(n, p.Field, p.States); ok {
				m[n] = v
			}
		}
		return m, nil
	case PartSplit:
		m := map[string]map[string]json.RawMessage{}
		for _, n := range t.names {
			if o := t.object(n, p.Subs); o != nil {
				m[n] = o
			}
		}
		return m, nil
	case PartRecords:
		l := []map[string]json.RawMessage{}
		for _, n := range t.names {
			o := t.object(n, p.Subs)
			if o == nil {
				continue
			}
			id, err := json.Marshal(n)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", n, err)
			}
			o[p.ID] = id
			l = append(l, o)
		}
		return l, nil
	case PartList:
		return t.listed(p.Field, []byte("true")), nil
	case PartEnum, PartEnumMap:
		m := map[string][]string{}
		for _, k := range p.Keys {
			m[k] = []string{}
		}
		for _, n := range t.names {
			v, ok := t.value(n, p.Field, StateNever)
			if !ok {
				continue
			}
			var s string
			if err := json.Unmarshal(v, &s); err != nil {
				return nil, fmt.Errorf("%s: %s: %w", n, p.Field, err)
			}
			if _, known := m[s]; !known && p.Kind == PartEnum {
				return nil, fmt.Errorf("%s: %s: unknown value %q", n, p.Field, s)
			}
			m[s] = append(m[s], n)
		}
		return m, nil
	}
	return nil, fmt.Errorf("unknown part kind %d", p.Kind)
}

// Doc returns the named table's document as JSON, with the same keys and
// values as the file it was dumped to (the order of keys in an object may
// differ; lists of entry names and records are sorted, as dumped).
func (t *Table) Doc(name string) ([]byte, error) {
	s, ok := t.schema.spec(name)
	if !ok {
		return nil, fmt.Errorf("%s: no table %q", t.schema.Name, name)
	}
	doc := map[string]any{}
	for k, v := range t.doc.Tables[name] {
		doc[k] = v
	}
	if src, ok := t.doc.Sources[name]; ok && s.Source == "" {
		doc["source"] = src
	}
	for _, p := range s.Parts {
		v, err := t.expand(p)
		if err != nil {
			return nil, fmt.Errorf("%s: %s: %w", t.schema.Name, name, err)
		}
		if p.root() {
			return t.marshal(v)
		}
		if p.Kind == PartEnum {
			m, _ := v.(map[string][]string)
			for k, l := range m {
				doc[k] = l
			}
			continue
		}
		doc[p.Key] = v
	}
	return t.marshal(doc)
}

// Decode decodes the named table's document (see [Table.Doc]) into v,
// as encoding/json would decode the dumped file.
func (t *Table) Decode(name string, v any) error {
	raw, err := t.Doc(name)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return fmt.Errorf("%s: decode %s: %w", t.schema.Name, name, err)
	}
	return nil
}

// marshal encodes v as JSON.
func (t *Table) marshal(v any) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("%s: encode: %w", t.schema.Name, err)
	}
	return b, nil
}
