package tablefile

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// profileMinFields is the fewest fields a profile groups: a single field
// is as short written on the entry as a profile reference.
const profileMinFields = 2

// builder collects the dumped tables' values per entry.
type builder struct {
	// schema is the file's layout.
	schema *Schema
	// fields are the entries' field values, by entry name then field.
	fields map[string]map[string]string
	// states are the entries' per-state values, by entry name then field.
	states map[string]map[string]string
	// sources are the tables' provenance texts.
	sources map[string]string
	// tables are the tables' keys that are not per entry.
	tables map[string]map[string]string
	// fieldOrder and stateOrder are the field names in the order they are
	// written.
	fieldOrder, stateOrder []string
	// share are the fields whose values may be shared, in written order.
	share []string
}

// Build makes a merged file laid out as s says from the dumped tables,
// keyed by table name (the file name without ".json", see
// [Schema.Tables]). Every table must be there. It checks that
// [Table.Doc] gives every table back with the same values before it
// returns.
func Build(s *Schema, docs map[string][]byte) ([]byte, error) {
	b := &builder{
		schema:  s,
		fields:  map[string]map[string]string{},
		states:  map[string]map[string]string{},
		sources: map[string]string{},
		tables:  map[string]map[string]string{},
		share:   s.shareFields(),
	}
	b.fieldOrder, b.stateOrder = s.order()
	for _, ts := range s.Specs {
		raw, ok := docs[ts.Name]
		if !ok {
			return nil, fmt.Errorf("%s: no table %q", s.Name, ts.Name)
		}
		if err := b.add(ts, raw); err != nil {
			return nil, fmt.Errorf("%s: %s: %w", s.Name, ts.Name, err)
		}
	}
	out := b.write()
	if err := check(s, out, docs); err != nil {
		return nil, err
	}
	return out, nil
}

// order returns the entry fields and the per-state fields in the order
// the specs name them, which is the order they are written in.
func (s *Schema) order() (fields, states []string) {
	add := func(f string, rule StateRule) {
		if rule != StateAlways && !slices.Contains(fields, f) {
			fields = append(fields, f)
		}
		if rule != StateNever && !slices.Contains(states, f) {
			states = append(states, f)
		}
	}
	for _, ts := range s.Specs {
		for _, p := range ts.Parts {
			if p.Kind != PartSplit && p.Kind != PartRecords {
				add(p.Field, p.States)
				continue
			}
			for _, sb := range p.Subs {
				add(sb.Field, sb.States)
			}
		}
	}
	return fields, states
}

// check loads out and compares every table it gives back with docs.
func check(s *Schema, out []byte, docs map[string][]byte) error {
	t, err := Load(s, out)
	if err != nil {
		return err
	}
	for _, ts := range s.Specs {
		got, err := t.Doc(ts.Name)
		if err != nil {
			return err
		}
		a, err := decode(docs[ts.Name])
		if err != nil {
			return fmt.Errorf("%s: %s: %w", s.Name, ts.Name, err)
		}
		ts.sortRecords(a)
		g, err := decode(got)
		if err != nil {
			return fmt.Errorf("%s: %s: %w", s.Name, ts.Name, err)
		}
		if !reflect.DeepEqual(a, g) {
			return fmt.Errorf("%s: %s does not come back unchanged", s.Name, ts.Name)
		}
	}
	return nil
}

// Equal reports whether a dumped table's document and the one [Table.Doc]
// gives back hold the same values, numbers compared as their text. A
// records list whose order means nothing (AnyOrder) is compared sorted.
func (s *Schema) Equal(name string, dumped, got []byte) (bool, error) {
	ts, ok := s.spec(name)
	if !ok {
		return false, fmt.Errorf("%s: no table %q", s.Name, name)
	}
	a, err := decode(dumped)
	if err != nil {
		return false, err
	}
	ts.sortRecords(a)
	g, err := decode(got)
	if err != nil {
		return false, err
	}
	return reflect.DeepEqual(a, g), nil
}

// sortRecords sorts, by name, the lists of the AnyOrder records parts of
// a decoded document.
func (ts Spec) sortRecords(doc any) {
	for _, p := range ts.Parts {
		if p.Kind != PartRecords || !p.AnyOrder {
			continue
		}
		node := doc
		if !p.root() {
			obj, ok := doc.(map[string]any)
			if !ok {
				continue
			}
			node = obj[p.Key]
		}
		l, ok := node.([]any)
		if !ok {
			continue
		}
		slices.SortStableFunc(l, func(x, y any) int {
			return strings.Compare(recordID(x, p.ID), recordID(y, p.ID))
		})
	}
}

// recordID returns the name a decoded record holds under id, "" if none.
func recordID(r any, id string) string {
	o, _ := r.(map[string]any)
	s, _ := o[id].(string)
	return s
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

// set records an entry's value of field.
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
func (b *builder) add(s Spec, raw []byte) error {
	doc, err := decode(raw)
	if err != nil {
		return err
	}
	if s.Source != "" {
		b.sources[s.Name] = s.Source
	}
	if len(s.Parts) == 1 && s.Parts[0].root() {
		return b.addPart(s.Parts[0], doc)
	}
	obj, ok := doc.(map[string]any)
	if !ok {
		return fmt.Errorf("document is not an object")
	}
	used := map[string]bool{"source": true}
	for _, p := range s.Parts {
		if p.Kind == PartEnum {
			for _, k := range p.Keys {
				used[k] = true
				if err := b.addList(p.Field, obj[k], quote(k)); err != nil {
					return fmt.Errorf("%s: %w", k, err)
				}
			}
			continue
		}
		used[p.Key] = true
		node, ok := obj[p.Key]
		if !ok {
			return fmt.Errorf("no key %q", p.Key)
		}
		if err := b.addPart(p, node); err != nil {
			return fmt.Errorf("%s: %w", p.Key, err)
		}
	}
	if src, ok := obj["source"]; ok {
		text, ok := src.(string)
		if !ok {
			return fmt.Errorf("source is not a string")
		}
		if s.Source != "" {
			return fmt.Errorf("has a source and the spec gives one")
		}
		b.sources[s.Name] = text
	}
	for k, v := range obj {
		if used[k] {
			continue
		}
		c, err := canon(v)
		if err != nil {
			return err
		}
		if b.tables[s.Name] == nil {
			b.tables[s.Name] = map[string]string{}
		}
		b.tables[s.Name][k] = c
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

// addList records a list of entry names, setting field to v on each. The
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
			return fmt.Errorf("entry %d is not a name", i)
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
func (b *builder) addPart(p Part, node any) error {
	switch p.Kind {
	case PartList:
		return b.addList(p.Field, node, "true")
	case PartEnumMap:
		m, ok := node.(map[string]any)
		if !ok {
			return fmt.Errorf("not an object")
		}
		for k, l := range m {
			if err := b.addList(p.Field, l, quote(k)); err != nil {
				return fmt.Errorf("%s: %w", k, err)
			}
		}
		return nil
	case PartRecords:
		return b.addRecords(p, node)
	case PartMap, PartSplit:
	default:
		return fmt.Errorf("unknown part kind %d", p.Kind)
	}
	m, ok := node.(map[string]any)
	if !ok {
		return fmt.Errorf("not an object")
	}
	for name, v := range m {
		if p.Kind == PartMap {
			if err := b.setValue(name, p.Field, v, p.States, p.Share); err != nil {
				return err
			}
			continue
		}
		o, ok := v.(map[string]any)
		if !ok || len(o) == 0 {
			return fmt.Errorf("%s: not an object with keys", name)
		}
		if err := b.addObject(name, p.Subs, o); err != nil {
			return err
		}
	}
	return nil
}

// addObject records the keys of one entry's object as the fields subs
// name.
func (b *builder) addObject(name string, subs []Sub, o map[string]any) error {
	for k, sv := range o {
		i := slices.IndexFunc(subs, func(s Sub) bool { return s.Key == k })
		if i < 0 {
			return fmt.Errorf("%s: unknown key %q", name, k)
		}
		if err := b.setValue(name, subs[i].Field, sv, subs[i].States, subs[i].Share); err != nil {
			return err
		}
	}
	return nil
}

// addRecords records a list of objects that each name their entry under
// p.ID. Unless p.AnyOrder the list must be sorted by name, as it is
// rebuilt sorted; no name may come twice.
func (b *builder) addRecords(p Part, node any) error {
	l, ok := node.([]any)
	if !ok {
		return fmt.Errorf("not a list")
	}
	seen := map[string]bool{}
	prev := ""
	for i, r := range l {
		o, ok := r.(map[string]any)
		if !ok {
			return fmt.Errorf("record %d is not an object", i)
		}
		name, ok := o[p.ID].(string)
		if !ok {
			return fmt.Errorf("record %d has no %q name", i, p.ID)
		}
		if seen[name] || !p.AnyOrder && i > 0 && name <= prev {
			return fmt.Errorf("records not sorted or %s twice", name)
		}
		seen[name], prev = true, name
		rest := make(map[string]any, len(o)-1)
		for k, v := range o {
			if k != p.ID {
				rest[k] = v
			}
		}
		if len(rest) == 0 {
			return fmt.Errorf("%s: record holds only its name", name)
		}
		if err := b.addObject(name, p.Subs, rest); err != nil {
			return err
		}
	}
	return nil
}

// setValue records a decoded value of an entry's field.
func (b *builder) setValue(name, field string, v any, rule StateRule, share bool) error {
	if v == nil {
		return fmt.Errorf("%s: %s is null", name, field)
	}
	if _, isString := v.(string); isString && share {
		return fmt.Errorf("%s: %s is a string, which a shared field cannot hold", name, field)
	}
	c, err := canon(v)
	if err != nil {
		return err
	}
	_, array := v.([]any)
	return b.set(name, field, c, rule == StateAlways || rule == StateIfArray && array)
}

// names returns every entry name the tables hold, sorted.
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
// entries have it than have no value at all. Entries whose value is under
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

// residual returns an entry's fields that differ from the defaults: its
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

// profileKey is the text of an entry's profile fields, "" if it has fewer
// than profileMinFields.
func (b *builder) profileKey(res map[string]string) string {
	var sb strings.Builder
	n := 0
	for _, f := range b.schema.ProfileFields {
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

// profiles groups entries with the same profile fields: every set shared
// by two or more entries becomes a profile named after its shortest entry
// name. It returns each entry's profile name and the profiles.
func (b *builder) profiles(names []string, res map[string]map[string]string) (map[string]string, map[string]map[string]string) {
	users := map[string][]string{}
	for _, n := range names {
		if k := b.profileKey(res[n]); k != "" {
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
		for _, f := range b.schema.ProfileFields {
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

// shared finds the per-state values, and the values of shared fields
// (those of res, after defaults), two or more entries have and that are
// longer than a reference to them: by field, the values by name (the
// shortest entry name that has it), and the name of each value.
func (b *builder) shared(names []string, res map[string]map[string]string) (map[string]map[string]string, map[string]map[string]string) {
	users := map[string]map[string][]string{}
	note := func(n, f, v string) {
		if users[f] == nil {
			users[f] = map[string][]string{}
		}
		users[f][v] = append(users[f][v], n)
	}
	for _, n := range names {
		for f, v := range b.states[n] {
			note(n, f, v)
		}
		for _, f := range b.share {
			if v, ok := res[n][f]; ok && v != string(null) {
				note(n, f, v)
			}
		}
	}
	out := map[string]map[string]string{}
	ref := map[string]map[string]string{}
	for f, byValue := range users {
		inStates := slices.Contains(b.stateOrder, f)
		for v, us := range byValue {
			if len(us) < 2 {
				continue
			}
			name := strings.TrimPrefix(shortest(us), "minecraft:")
			if !inStates && len(v) <= len(quote(name)) {
				continue
			}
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

// write writes the merged file: one line per source, table, default,
// profile and entry.
func (b *builder) write() []byte {
	names := b.names()
	defs := b.defaults(names)
	res := make(map[string]map[string]string, len(names))
	for _, n := range names {
		res[n] = b.residual(n, defs)
	}
	of, profs := b.profiles(names, res)
	shared, ref := b.shared(names, res)
	pf := b.schema.ProfileFields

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
	tableNames := b.schema.Tables()
	section(keySources, false, sortedIn(tableNames, b.sources), func(k string) string { return quote(b.sources[k]) })
	section(keyTables, false, sortedIn(tableNames, b.tables), func(k string) string {
		return object(sortedKeys(b.tables[k]), b.tables[k])
	})
	section(keyDefaults, false, sortedIn(b.fieldOrder, defs), func(k string) string { return defs[k] })
	section(keyProfiles, false, sortedKeys(profs), func(k string) string { return object(pf, profs[k]) })
	section(keyShared, false, sortedIn(append(slices.Clone(b.stateOrder), b.share...), shared), func(f string) string {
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
	section(b.schema.Entries, true, names, func(n string) string {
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
			if p, ok := of[n]; ok && slices.Contains(pf, f) && profs[p][f] == v {
				continue
			}
			if r, ok := ref[f][v]; ok && slices.Contains(b.share, f) {
				v = quote(r)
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
