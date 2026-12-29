package data

import (
	"crypto/sha512"
	_ "embed"
	"sort"
)

// skinModels holds the SHA-512 sum of every skin model the game sells, one after another in ascending order.
//
//go:embed files/bds/skin_models.bin
var skinModels string

// SoldSkinModel reports whether sum is the SHA-512 sum of the model of a skin the game sells, or of its own player
// models. It is taken over the model's JSON as the game writes it: one line for each value, keys in order. Only the
// sums are known here, not the models.
func SoldSkinModel(sum [sha512.Size]byte) bool {
	want := string(sum[:])
	at := func(i int) string { return skinModels[i*sha512.Size : (i+1)*sha512.Size] }
	n := len(skinModels) / sha512.Size
	i := sort.Search(n, func(i int) bool { return at(i) >= want })
	return i < n && at(i) == want
}
