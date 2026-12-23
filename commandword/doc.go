// Package commandword names every word the current version's commands take, such as Masked for
// the "masked" of /clone. Names with a namespace (structures, item tags) and the lists with a
// package of their own (effectname, enchantname, featurename) are left out.
//
// The constants are generated from data/files/bds/commands.json by cmd/gennames
// (go generate in package blockname). The package imports nothing.
package commandword
