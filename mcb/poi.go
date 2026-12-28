package mcb

import "fmt"

// The roots of the definitions of points of interest.
const (
	// rootPOIBlock starts a type of point of interest.
	rootPOIBlock = "minecraft:poi_block"
	// rootPOITag starts a group of types.
	rootPOITag = "minecraft:poi_tag"
)

// POIBlock is a type of point of interest: blocks the world keeps the places of.
type POIBlock struct {
	// Identifier is its name, such as minecraft:home.
	Identifier string
	// Tickets is how many mobs one can take in at once.
	Tickets uint8
	// Range is how near counts as there, in blocks.
	Range uint8
	// Blocks are the names of the blocks that are one.
	Blocks []string
	// Tags are the groups it is in, without the #.
	Tags []string
}

// POITag is a group of types that holds other groups.
type POITag struct {
	// Identifier is its name without the #, such as minecraft:village.
	Identifier string
	// Tags are the groups whose types are in it too.
	Tags []string
}

// DecodePOIBlock reads a type of point of interest: the name, two bytes and two lists of
// strings after the root. It fails on anything it does not know.
func DecodePOIBlock(b []byte) (POIBlock, error) {
	r, err := openPOI(b, rootPOIBlock)
	if err != nil {
		return POIBlock{}, err
	}
	p := POIBlock{Identifier: r.str(), Tickets: r.u8(), Range: r.u8(), Blocks: r.strs(), Tags: r.strs()}
	return p, r.end(p.Identifier)
}

// DecodePOITag reads a group of types: the name and the list of groups in it. A second list,
// empty in the game's own files, is not known, so a file that uses it fails.
func DecodePOITag(b []byte) (POITag, error) {
	r, err := openPOI(b, rootPOITag)
	if err != nil {
		return POITag{}, err
	}
	t := POITag{Identifier: r.str(), Tags: r.strs()}
	if n := r.count(); n != 0 {
		return t, fmt.Errorf("mcb: %s: %d entries in a list not known", t.Identifier, n)
	}
	return t, r.end(t.Identifier)
}

// openPOI opens a definition that must start with root.
func openPOI(b []byte, root string) (*reader, error) {
	r, got, err := open(b)
	if err == nil && got != root {
		err = fmt.Errorf("mcb: %q instead of %q", got, root)
	}
	return r, err
}

// strs reads a list of strings.
func (r *reader) strs() []string {
	var out []string
	for n := r.count(); n > 0 && r.err == nil; n-- {
		out = append(out, r.str())
	}
	return out
}

// end is the first error of reading the definition of name, or one for bytes left over.
func (r *reader) end(name string) error {
	if r.err != nil {
		return fmt.Errorf("mcb: %s: %w", name, r.err)
	}
	if n := r.r.Len(); n != 0 {
		return fmt.Errorf("mcb: %s: %d bytes left over", name, n)
	}
	return nil
}
