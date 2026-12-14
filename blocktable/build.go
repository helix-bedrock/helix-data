package blocktable

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// profileMinFields is the fewest fields a profile groups: a single field
// is as short written on the block as a profile reference.
const profileMinFields = 2

// builder collects the dumped tables' values per block.
type builder struct {
	// fields are the blocks' field values, by block name then field.
	fields map[string]map[string]string
	// states are the blocks' per-state values, by block name then field.
	states map[string]map[string]string
	// sources are the tables' provenance texts.
	sources map[string]string
	// tables are the tables' keys that are not per block.
	tables map[string]map[string]string
	// fieldOrder and stateOrder are the field names in the order they are
	// written.
	fieldOrder, stateOrder []string
}

// Build makes blocks.json from the dumped tables, keyed by table name
// (the file name without ".json", see [Tables]). Every table must be
// there. It checks that [Table.Doc] gives every table back with the same
// values before it returns.
func Build(docs map[string][]byte) ([]byte, error) {
	b := &builder{
		fields:  map[string]map[string]string{},
		states:  map[string]map[string]string{},
		sources: map[string]string{},
		tables:  map[string]map[string]string{},
	}
	b.fieldOrder, b.stateOrder = order()
	for _, s := range specs() {
		raw, ok := docs[s.name]
		if !ok {
			return nil, fmt.Errorf("blocktable: no table %q", s.name)
		}
		if err := b.add(s, raw); err != nil {
			return nil, fmt.Errorf("blocktable: %s: %w", s.name, err)
		}
	}
	out := b.write()
	if err := check(out, docs); err != nil {
		return nil, err
	}
	return out, nil
}

// order returns the block fields and the per-state fields in the order
// the specs name them, which is the order they are written in.
func order() (fields, states []string) {
	add := func(l *[]string, f string, rule stateRule) {
		if rule != stateAlways && !slices.Contains(*l, f) {
			*l = append(*l, f)
		}
	}
	for _, s := range specs() {
		for _, p := range s.parts {
			if p.kind != partSplit {
				add(&fields, p.field, p.states)
				if p.states != stateNever && !slices.Contains(states, p.field) {
					states = append(states, p.field)
				}
				continue
			}
			for _, sb := range p.subs {
				add(&fields, sb.field, sb.states)
				if sb.states != stateNever && !slices.Contains(states, sb.field) {
					states = append(states, sb.field)
				}
			}
		}
	}
	return fields, states
}

// check loads out and compares every table it gives back with docs.
func check(out []byte, docs map[string][]byte) error {
	t, err := Load(out)
	if err != nil {
		return err
	}
	for _, s := range specs() {
		got, err := t.Doc(s.name)
		if err != nil {
			return err
		}
		a, err := decode(docs[s.name])
		if err != nil {
			return fmt.Errorf("blocktable: %s: %w", s.name, err)
		}
		g, err := decode(got)
		if err != nil {
			return fmt.Errorf("blocktable: %s: %w", s.name, err)
		}
		if !reflect.DeepEqual(a, g) {
			return fmt.Errorf("blocktable: %s does not come back unchanged", s.name)
		}
	}
	return nil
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

// canon encodes a decoded value as compact JSON with sorted object keys,
// so equal values have equal text. Numbers keep their dumped text.
func canon(v any) (string, error) {
	var buf bytes.Buffer
	e := json.NewEncoder(&buf)
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil {
		return "", fmt.Errorf("encode: %w", err)
	}
	return strings.TrimSuffix(buf.String(), "\n"), nil
}

// set records a block's value of field.
func (b *builder) set(name, field, v string, inStates bool) error {
	m := b.fields
	if inStates {
		m = b.states
	}
	if m[name] == nil {
		m[name] = map[string]string{}
	}
	if old, ok := m[name][field]; ok && old != v {
		return fmt.Errorf("%s: %s is both %s and %s", name, field, old, v)
	}
	m[name][field] = v
	return nil
}

// add records one dumped table.
func (b *builder) add(s tableSpec, raw []byte) error {
	doc, err := decode(raw)
	if err != nil {
		return err
	}
	if len(s.parts) == 1 && s.parts[0].root() {
		return b.addPart(s.parts[0], doc)
	}
	obj, ok := doc.(map[string]any)
	if !ok {
		return fmt.Errorf("document is not an object")
	}
	used := map[string]bool{"source": true}
	for _, p := range s.parts {
		if p.kind == partEnum {
			for _, k := range p.keys {
				used[k] = true
				if err := b.addList(p.field, obj[k], quote(k)); err != nil {
					return fmt.Errorf("%s: %w", k, err)
				}
			}
			continue
		}
		used[p.key] = true
		node, ok := obj[p.key]
		if !ok {
			return fmt.Errorf("no key %q", p.key)
		}
		if err := b.addPart(p, node); err != nil {
			return fmt.Errorf("%s: %w", p.key, err)
		}
	}
	if src, ok := obj["source"]; ok {
		text, ok := src.(string)
		if !ok {
			return fmt.Errorf("source is not a string")
		}
		b.sources[s.name] = text
	}
	for k, v := range obj {
		if used[k] {
			continue
		}
		c, err := canon(v)
		if err != nil {
			return err
		}
		if b.tables[s.name] == nil {
			b.tables[s.name] = map[string]string{}
		}
		b.tables[s.name][k] = c
	}
	return nil
}

// quote returns s as a JSON string.
func quote(s string) string {
	c, err := canon(s)
	if err != nil {
		return `""`
	}
	return c
}

// addList records a list of block names, setting field to v on each. The
// list must be sorted with no name twice, as it is rebuilt sorted.
func (b *builder) addList(field string, node any, v string) error {
	l, ok := node.([]any)
	if !ok {
		return fmt.Errorf("not a list")
	}
	prev := ""
	for i, e := range l {
		n, ok := e.(string)
		if !ok {
			return fmt.Errorf("entry %d is not a block name", i)
		}
		if i > 0 && n <= prev {
			return fmt.Errorf("list not sorted at %s", n)
		}
		prev = n
		if err := b.set(n, field, v, false); err != nil {
			return err
		}
	}
	return nil
}

// addPart records one part of a table.
func (b *builder) addPart(p part, node any) error {
	switch p.kind {
	case partList:
		return b.addList(p.field, node, "true")
	case partEnumMap:
		m, ok := node.(map[string]any)
		if !ok {
			return fmt.Errorf("not an object")
		}
		for k, l := range m {
			if err := b.addList(p.field, l, quote(k)); err != nil {
				return fmt.Errorf("%s: %w", k, err)
			}
		}
		return nil
	case partMap, partSplit:
	default:
		return fmt.Errorf("unknown part kind %d", p.kind)
	}
	m, ok := node.(map[string]any)
	if !ok {
		return fmt.Errorf("not an object")
	}
	for name, v := range m {
		if p.kind == partMap {
			if err := b.setValue(name, p.field, v, p.states); err != nil {
				return err
			}
			continue
		}
		o, ok := v.(map[string]any)
		if !ok || len(o) == 0 {
			return fmt.Errorf("%s: not an object with keys", name)
		}
		for k, sv := range o {
			i := slices.IndexFunc(p.subs, func(s sub) bool { return s.key == k })
			if i < 0 {
				return fmt.Errorf("%s: unknown key %q", name, k)
			}
			if err := b.setValue(name, p.subs[i].field, sv, p.subs[i].states); err != nil {
				return err
			}
		}
	}
	return nil
}

// setValue records a decoded value of a block's field.
func (b *builder) setValue(name, field string, v any, rule stateRule) error {
	if v == nil {
		return fmt.Errorf("%s: %s is null", name, field)
	}
	c, err := canon(v)
	if err != nil {
		return err
	}
	_, array := v.([]any)
	return b.set(name, field, c, rule == stateAlways || rule == stateIfArray && array)
}

// names returns every block name the tables hold, sorted.
func (b *builder) names() []string {
	seen := map[string]bool{}
	for n := range b.fields {
		seen[n] = true
	}
	for n := range b.states {
		seen[n] = true
	}
	out := make([]string, 0, len(seen))
	for n := range seen {
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}

// defaults picks each field's default: its most common value, when more
// blocks have it than have no value at all. Blocks whose value is under
// "states" are not counted.
func (b *builder) defaults(names []string) map[string]string {
	out := map[string]string{}
	for _, f := range b.fieldOrder {
		count := map[string]int{}
		absent := 0
		for _, n := range names {
			if _, ok := b.states[n][f]; ok {
				continue
			}
			if v, ok := b.fields[n][f]; ok {
				count[v]++
			} else {
				absent++
			}
		}
		best, bestN := "", 0
		for v, c := range count {
			if c > bestN || c == bestN && v < best {
				best, bestN = v, c
			}
		}
		if bestN > absent {
			out[f] = best
		}
	}
	return out
}

// residual returns a block's fields that differ from the defaults: its
// value, or null where a field with a default has none.
func (b *builder) residual(name string, defaults map[string]string) map[string]string {
	out := map[string]string{}
	for _, f := range b.fieldOrder {
		if _, ok := b.states[name][f]; ok {
			continue
		}
		v, ok := b.fields[name][f]
		d, hasD := defaults[f]
		switch {
		case ok && hasD && v == d:
		case ok:
			out[f] = v
		case hasD:
			out[f] = string(null)
		}
	}
	return out
}

// profileKey is the text of a block's profile fields, "" if it has fewer
// than profileMinFields.
func profileKey(res map[string]string) string {
	var sb strings.Builder
	n := 0
	for _, f := range profileFields {
		if v, ok := res[f]; ok {
			sb.WriteString(f + "=" + v + ";")
			n++
		}
	}
	if n < profileMinFields {
		return ""
	}
	return sb.String()
}

// profiles groups blocks with the same profile fields: every set shared
// by two or more blocks becomes a profile named after its shortest block
// name. It returns each block's profile name and the profiles.
func profiles(names []string, res map[string]map[string]string) (map[string]string, map[string]map[string]string) {
	users := map[string][]string{}
	for _, n := range names {
		if k := profileKey(res[n]); k != "" {
			users[k] = append(users[k], n)
		}
	}
	of := map[string]string{}
	out := map[string]map[string]string{}
	for _, us := range users {
		if len(us) < 2 {
			continue
		}
		first := shortest(us)
		p := strings.TrimPrefix(first, "minecraft:")
		fields := map[string]string{}
		for _, f := range profileFields {
			if v, ok := res[first][f]; ok {
				fields[f] = v
			}
		}
		out[p] = fields
		for _, u := range us {
			of[u] = p
		}
	}
	return of, out
}

// shared finds the per-state values two or more blocks have: by field,
// the values by name (the shortest block name that has it), and the name
// of each value.
func (b *builder) shared(names []string) (map[string]map[string]string, map[string]map[string]string) {
	users := map[string]map[string][]string{}
	for _, n := range names {
		for f, v := range b.states[n] {
			if users[f] == nil {
				users[f] = map[string][]string{}
			}
			users[f][v] = append(users[f][v], n)
		}
	}
	out := map[string]map[string]string{}
	ref := map[string]map[string]string{}
	for f, byValue := range users {
		for v, us := range byValue {
			if len(us) < 2 {
				continue
			}
			name := strings.TrimPrefix(shortest(us), "minecraft:")
			if out[f] == nil {
				out[f], ref[f] = map[string]string{}, map[string]string{}
			}
			out[f][name], ref[f][v] = v, name
		}
	}
	return out, ref
}

// shortest returns the shortest name, the first in order among equals.
func shortest(names []string) string {
	return slices.MinFunc(names, func(a, b string) int {
		if len(a) != len(b) {
			return len(a) - len(b)
		}
		return strings.Compare(a, b)
	})
}

// write writes blocks.json: one line per source, table, default, profile
// and block.
func (b *builder) write() []byte {
	names := b.names()
	defs := b.defaults(names)
	res := make(map[string]map[string]string, len(names))
	for _, n := range names {
		res[n] = b.residual(n, defs)
	}
	of, profs := profiles(names, res)
	shared, ref := b.shared(names)

	var w bytes.Buffer
	w.WriteString("{\n")
	section := func(key string, last bool, keys []string, line func(k string) string) {
		w.WriteString(" " + quote(key) + ": {")
		for i, k := range keys {
			if i > 0 {
				w.WriteString(",")
			}
			w.WriteString("\n  " + quote(k) + ": " + line(k))
		}
		w.WriteString("\n }")
		if !last {
			w.WriteString(",")
		}
		w.WriteString("\n")
	}
	tableNames := Tables()
	section("sources", false, sortedIn(tableNames, b.sources), func(k string) string { return quote(b.sources[k]) })
	section("tables", false, sortedIn(tableNames, b.tables), func(k string) string {
		return object(sortedKeys(b.tables[k]), b.tables[k])
	})
	section("defaults", false, sortedIn(b.fieldOrder, defs), func(k string) string { return defs[k] })
	pnames := sortedKeys(profs)
	section("profiles", false, pnames, func(k string) string { return object(profileFields, profs[k]) })
	section("shared", false, sortedIn(b.stateOrder, shared), func(f string) string {
		var sb strings.Builder
		sb.WriteString("{")
		for i, name := range sortedKeys(shared[f]) {
			if i > 0 {
				sb.WriteString(",")
			}
			sb.WriteString("\n   " + quote(name) + ": " + shared[f][name])
		}
		sb.WriteString("\n  }")
		return sb.String()
	})
	section("blocks", true, names, func(n string) string {
		e := map[string]string{}
		keys := []string{}
		if p, ok := of[n]; ok {
			keys = append(keys, keyProfile)
			e[keyProfile] = quote(p)
		}
		for _, f := range b.fieldOrder {
			v, ok := res[n][f]
			if !ok {
				continue
			}
			if p, ok := of[n]; ok && slices.Contains(profileFields, f) && profs[p][f] == v {
				continue
			}
			keys = append(keys, f)
			e[f] = v
		}
		if len(b.states[n]) > 0 {
			keys = append(keys, keyStates)
			st := map[string]string{}
			for f, v := range b.states[n] {
				if r, ok := ref[f][v]; ok {
					v = quote(r)
				}
				st[f] = v
			}
			e[keyStates] = object(b.stateOrder, st)
		}
		return object(keys, e)
	})
	w.WriteString("}\n")
	return w.Bytes()
}

// object writes the keys of m that order names, in that order, as a JSON
// object on one line. The values are JSON already.
func object(order []string, m map[string]string) string {
	var sb strings.Builder
	sb.WriteString("{")
	first := true
	for _, k := range order {
		v, ok := m[k]
		if !ok {
			continue
		}
		if !first {
			sb.WriteString(",")
		}
		first = false
		sb.WriteString(quote(k) + ":" + v)
	}
	sb.WriteString("}")
	return sb.String()
}

// sortedIn returns the names in order that are keys of m.
func sortedIn[V any](order []string, m map[string]V) []string {
	var out []string
	for _, k := range order {
		if _, ok := m[k]; ok && !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	return out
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
