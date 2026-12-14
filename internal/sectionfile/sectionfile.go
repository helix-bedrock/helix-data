// Package sectionfile is the format of helix-data's merged files whose
// tables keep their values as dumped (entities.json, jigsaw.json,
// worldgen.json): several dumped tables in one file, each under a section of
// its own or, for tables keyed by the same names (an entity's definition and
// its spawn rules), as fields of one entry per name. Unlike
// internal/tablefile there are no defaults or profiles: every value is
// written compact with its keys in the dumped order, numbers as their dumped
// text. A [Schema] says which tables a file holds; [Build] writes a file
// from the dumped tables and checks it, and [Load] reads it, giving each
// table back in its dumped shape through [Table.Doc].
//
// The package uses only the standard library, so the world generator and the
// entity library can read these files without the rest of helix-data's
// dependencies.
package sectionfile

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// keySources is the section of each table's provenance text.
const keySources = "sources"

// keySource is the key of a dumped document's provenance text.
const keySource = "source"

// Spec is one dumped table: its name (the file it was dumped to, without
// ".json") and where its values go in the merged file.
type Spec struct {
	// Name is the table's name.
	Name string
	// Source is the table's provenance when its document holds none (a
	// document that is one object keyed by name); "" when the document has
	// a "source" key of its own.
	Source string
	// Section is the top-level key of the merged file the table goes
	// under; "" means Name.
	Section string
	// Field, when set, says the document is an object keyed by entry name
	// whose values go under this field of the entry of the same name in
	// Section; tables naming the same Section share its entries. When ""
	// the document, less its "source", is the section's value.
	Field string
	// Lines is how a section that is a document is written: 1 puts each of
	// its keys on a line of its own, 2 also puts each element of a key's
	// list or object on a line of its own. A Field section is always one
	// line per entry.
	Lines int
}

// section returns the top-level key the table goes under.
func (s Spec) section() string {
	if s.Section != "" {
		return s.Section
	}
	return s.Name
}

// Schema is one merged file's layout.
type Schema struct {
	// Name prefixes every error, such as "jigsawtable".
	Name string
	// Specs are the tables the file holds, in the order their sections
	// (and an entry's fields) are written.
	Specs []Spec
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

// sections returns the file's sections in the order they are written, and
// for each the specs that write to it.
func (s *Schema) sections() ([]string, map[string][]Spec) {
	var order []string
	by := map[string][]Spec{}
	for _, ts := range s.Specs {
		k := ts.section()
		if _, ok := by[k]; !ok {
			order = append(order, k)
		}
		by[k] = append(by[k], ts)
	}
	return order, by
}

// check reports a schema that cannot be written: a section a document and
// a Field section at once, two tables of one field, or a section named
// "sources".
func (s *Schema) check() error {
	order, by := s.sections()
	for _, k := range order {
		if k == keySources {
			return fmt.Errorf("%s: a table cannot be written under %q", s.Name, k)
		}
		specs := by[k]
		fields := map[string]bool{}
		for _, ts := range specs {
			if ts.Field == "" && len(specs) > 1 {
				return fmt.Errorf("%s: section %q holds a document and another table", s.Name, k)
			}
			if ts.Field != "" && fields[ts.Field] {
				return fmt.Errorf("%s: section %q has field %q twice", s.Name, k, ts.Field)
			}
			fields[ts.Field] = true
		}
	}
	return nil
}

// Table is a merged file loaded. It is read only once loaded, so any
// goroutine may call its methods at any time.
type Table struct {
	// schema is the file's layout.
	schema *Schema
	// sources is each table's provenance text, by table name.
	sources map[string]string
	// docs are the sections that are documents, by section name, each by
	// key.
	docs map[string]map[string]json.RawMessage
	// entries are the Field sections, by section name, then entry name,
	// then field.
	entries map[string]map[string]map[string]json.RawMessage
}

// Load reads a merged file laid out as s says.
func Load(s *Schema, raw []byte) (*Table, error) {
	if err := s.check(); err != nil {
		return nil, err
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(raw, &top); err != nil {
		return nil, fmt.Errorf("%s: decode: %w", s.Name, err)
	}
	t := &Table{
		schema:  s,
		docs:    map[string]map[string]json.RawMessage{},
		entries: map[string]map[string]map[string]json.RawMessage{},
	}
	if src, ok := top[keySources]; ok {
		if err := json.Unmarshal(src, &t.sources); err != nil {
			return nil, fmt.Errorf("%s: decode sources: %w", s.Name, err)
		}
	}
	order, by := s.sections()
	for _, k := range order {
		sec, ok := top[k]
		if !ok {
			return nil, fmt.Errorf("%s: no section %q", s.Name, k)
		}
		var err error
		if by[k][0].Field != "" {
			var m map[string]map[string]json.RawMessage
			err = json.Unmarshal(sec, &m)
			t.entries[k] = m
		} else {
			var m map[string]json.RawMessage
			err = json.Unmarshal(sec, &m)
			t.docs[k] = m
		}
		if err != nil {
			return nil, fmt.Errorf("%s: decode %s: %w", s.Name, k, err)
		}
	}
	return t, nil
}

// Doc returns the named table's document as JSON, with the same keys and
// values as the file it was dumped to: values below the document's own
// keys keep their dumped key order and number text; the document's keys
// come sorted.
func (t *Table) Doc(name string) ([]byte, error) {
	ts, ok := t.schema.spec(name)
	if !ok {
		return nil, fmt.Errorf("%s: no table %q", t.schema.Name, name)
	}
	doc := map[string]json.RawMessage{}
	if ts.Field != "" {
		for n, fields := range t.entries[ts.section()] {
			if v, ok := fields[ts.Field]; ok {
				doc[n] = v
			}
		}
		return t.marshal(doc)
	}
	for k, v := range t.docs[ts.section()] {
		doc[k] = v
	}
	if src, ok := t.sources[name]; ok && ts.Source == "" {
		q, err := t.marshal(src)
		if err != nil {
			return nil, err
		}
		doc[keySource] = q
	}
	return t.marshal(doc)
}

// Decode decodes the named table's document (see [Table.Doc]) into v, as
// encoding/json would decode the dumped file.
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

// marshal encodes v as compact JSON, leaving "<", ">" and "&" as they are.
func (t *Table) marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	e := json.NewEncoder(&buf)
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil {
		return nil, fmt.Errorf("%s: encode: %w", t.schema.Name, err)
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

// Build makes a merged file laid out as s says from the dumped tables,
// keyed by table name (the file name without ".json", see
// [Schema.Tables]). Every table must be there. It checks that [Table.Doc]
// gives every table back with the same values before it returns.
func Build(s *Schema, docs map[string][]byte) ([]byte, error) {
	if err := s.check(); err != nil {
		return nil, err
	}
	sources := map[string]string{}
	secDocs := map[string]map[string]json.RawMessage{}
	entries := map[string]map[string]map[string]json.RawMessage{}
	for _, ts := range s.Specs {
		raw, ok := docs[ts.Name]
		if !ok {
			return nil, fmt.Errorf("%s: no table %q", s.Name, ts.Name)
		}
		var m map[string]json.RawMessage
		if err := json.Unmarshal(raw, &m); err != nil {
			return nil, fmt.Errorf("%s: %s: document is not an object: %w", s.Name, ts.Name, err)
		}
		if ts.Source != "" {
			sources[ts.Name] = ts.Source
		}
		if src, ok := m[keySource]; ok && ts.Field == "" {
			var text string
			if err := json.Unmarshal(src, &text); err != nil {
				return nil, fmt.Errorf("%s: %s: source is not a string", s.Name, ts.Name)
			}
			if ts.Source != "" {
				return nil, fmt.Errorf("%s: %s: has a source and the spec gives one", s.Name, ts.Name)
			}
			sources[ts.Name] = text
			delete(m, keySource)
		}
		if ts.Field == "" {
			secDocs[ts.section()] = m
			continue
		}
		sec := entries[ts.section()]
		if sec == nil {
			sec = map[string]map[string]json.RawMessage{}
			entries[ts.section()] = sec
		}
		for n, v := range m {
			if bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
				return nil, fmt.Errorf("%s: %s: %s is null", s.Name, ts.Name, n)
			}
			if sec[n] == nil {
				sec[n] = map[string]json.RawMessage{}
			}
			sec[n][ts.Field] = v
		}
	}
	out, err := write(s, sources, secDocs, entries)
	if err != nil {
		return nil, err
	}
	if err := checkBuilt(s, out, docs); err != nil {
		return nil, err
	}
	return out, nil
}

// write writes the merged file: the sources, then each section in schema
// order, one line per key, element or entry as the specs say.
func write(s *Schema, sources map[string]string, secDocs map[string]map[string]json.RawMessage, entries map[string]map[string]map[string]json.RawMessage) ([]byte, error) {
	var w bytes.Buffer
	w.WriteString("{\n " + quote(keySources) + ": {")
	first := true
	for _, ts := range s.Specs {
		src, ok := sources[ts.Name]
		if !ok {
			continue
		}
		if !first {
			w.WriteString(",")
		}
		first = false
		w.WriteString("\n  " + quote(ts.Name) + ": " + quote(src))
	}
	w.WriteString("\n }")
	order, by := s.sections()
	for _, k := range order {
		w.WriteString(",\n " + quote(k) + ": ")
		specs := by[k]
		if specs[0].Field == "" {
			if err := writeObject(&w, secDocs[k], specs[0].Lines, "  "); err != nil {
				return nil, fmt.Errorf("%s: %s: %w", s.Name, k, err)
			}
			continue
		}
		sec := entries[k]
		lines := make(map[string]json.RawMessage, len(sec))
		for n, fields := range sec {
			var e bytes.Buffer
			e.WriteString("{")
			n0 := e.Len()
			for _, ts := range specs {
				v, ok := fields[ts.Field]
				if !ok {
					continue
				}
				if e.Len() > n0 {
					e.WriteString(",")
				}
				e.WriteString(quote(ts.Field) + ":")
				if err := json.Compact(&e, v); err != nil {
					return nil, fmt.Errorf("%s: %s: %s: %w", s.Name, k, n, err)
				}
			}
			e.WriteString("}")
			lines[n] = e.Bytes()
		}
		if err := writeObject(&w, lines, 1, "  "); err != nil {
			return nil, fmt.Errorf("%s: %s: %w", s.Name, k, err)
		}
	}
	w.WriteString("\n}\n")
	return w.Bytes(), nil
}

// writeObject writes m with its keys sorted: with lines 0 on one line,
// else one key per line indented by indent, each value written with
// lines-1.
func writeObject(w *bytes.Buffer, m map[string]json.RawMessage, lines int, indent string) error {
	if lines <= 0 {
		w.WriteString("{")
		for i, k := range sortedKeys(m) {
			if i > 0 {
				w.WriteString(",")
			}
			w.WriteString(quote(k) + ":")
			if err := json.Compact(w, m[k]); err != nil {
				return fmt.Errorf("%s: %w", k, err)
			}
		}
		w.WriteString("}")
		return nil
	}
	if len(m) == 0 {
		w.WriteString("{}")
		return nil
	}
	w.WriteString("{")
	for i, k := range sortedKeys(m) {
		if i > 0 {
			w.WriteString(",")
		}
		w.WriteString("\n" + indent + quote(k) + ": ")
		if err := writeValue(w, m[k], lines-1, indent+" "); err != nil {
			return fmt.Errorf("%s: %w", k, err)
		}
	}
	w.WriteString("\n" + indent[:len(indent)-1] + "}")
	return nil
}

// writeValue writes one value: compact with lines 0, else a list with one
// element per line or an object as writeObject does. A value that is
// neither is written compact.
func writeValue(w *bytes.Buffer, v json.RawMessage, lines int, indent string) error {
	t := bytes.TrimSpace(v)
	if lines <= 0 || len(t) == 0 || (t[0] != '[' && t[0] != '{') {
		return json.Compact(w, v)
	}
	if t[0] == '{' {
		// Key order below this level is kept, so only a whole object
		// written one key per line is re-ordered; its order is not read.
		var m map[string]json.RawMessage
		if err := json.Unmarshal(t, &m); err != nil {
			return err
		}
		return writeObject(w, m, lines, indent)
	}
	var l []json.RawMessage
	if err := json.Unmarshal(t, &l); err != nil {
		return err
	}
	if len(l) == 0 {
		w.WriteString("[]")
		return nil
	}
	w.WriteString("[")
	for i, e := range l {
		if i > 0 {
			w.WriteString(",")
		}
		w.WriteString("\n" + indent)
		if err := writeValue(w, e, lines-1, indent+" "); err != nil {
			return fmt.Errorf("[%d]: %w", i, err)
		}
	}
	w.WriteString("\n" + indent[:len(indent)-1] + "]")
	return nil
}

// checkBuilt loads out and compares every table it gives back with docs.
func checkBuilt(s *Schema, out []byte, docs map[string][]byte) error {
	t, err := Load(s, out)
	if err != nil {
		return err
	}
	for _, ts := range s.Specs {
		got, err := t.Doc(ts.Name)
		if err != nil {
			return err
		}
		ok, err := Equal(docs[ts.Name], got)
		if err != nil {
			return fmt.Errorf("%s: %s: %w", s.Name, ts.Name, err)
		}
		if !ok {
			return fmt.Errorf("%s: %s does not come back unchanged", s.Name, ts.Name)
		}
	}
	return nil
}

// Equal reports whether two documents hold the same values, numbers
// compared as their text.
func Equal(a, b []byte) (bool, error) {
	x, err := decode(a)
	if err != nil {
		return false, err
	}
	y, err := decode(b)
	if err != nil {
		return false, err
	}
	return reflect.DeepEqual(x, y), nil
}

// decode decodes JSON keeping numbers as their text.
func decode(raw []byte) (any, error) {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	return v, nil
}

// quote returns s as a JSON string, leaving "<", ">" and "&" as they are.
func quote(s string) string {
	var buf bytes.Buffer
	e := json.NewEncoder(&buf)
	e.SetEscapeHTML(false)
	_ = e.Encode(s) // a string always encodes
	return strings.TrimSuffix(buf.String(), "\n")
}

// sortedKeys returns the keys of m, sorted.
func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
