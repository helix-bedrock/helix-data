// Package blockname names every vanilla block of the current Minecraft
// version by its full name, such as Stone for "minecraft:stone".
//
// The constants are generated from data/files/block_states.nbt by
// cmd/gennames, so they always match the block states helix-data ships. The
// package imports nothing, so any Helix library, the engine, its plugin API
// and the script API can use the same names.
package blockname

//go:generate go run ../cmd/gennames -root ..
