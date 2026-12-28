// Package enchantname names every vanilla enchantment of the current Minecraft version
// without the minecraft: namespace, as the game's files and commands write
// it, such as SilkTouch for "silk_touch".
//
// The constants are generated from data/files/bds/commands.json by cmd/gennames
// (go generate in package blockname). The package imports nothing.
package enchantname
