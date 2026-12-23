// Package identifier has the namespace of Minecraft's own identifiers and what is done with it:
// "minecraft:stone" is the full identifier of "stone". It imports nothing but strings.
package identifier

import "strings"

const (
	// Namespace is the namespace of everything Mojang makes.
	Namespace = "minecraft"
	// Separator stands between a namespace and a name.
	Separator = ":"
	// Prefix is what a full identifier of Mojang's starts with.
	Prefix = Namespace + Separator
	// TagPrefix marks a group of things instead of one, before the group's identifier, as in
	// "#minecraft:village".
	TagPrefix = "#"
)

// Full returns name with a namespace: Mojang's when it has none, as the game reads a bare name.
func Full(name string) string {
	if strings.Contains(name, Separator) {
		return name
	}
	return Prefix + name
}

// Short returns name without Mojang's namespace. Any other namespace stays.
func Short(name string) string { return strings.TrimPrefix(name, Prefix) }

// Vanilla reports whether name is in Mojang's namespace.
func Vanilla(name string) bool { return strings.HasPrefix(name, Prefix) }
