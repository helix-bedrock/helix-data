package data_test

import (
	"bytes"
	"crypto/sha512"
	"encoding/hex"
	"io/fs"
	"testing"

	"github.com/helix-bedrock/helix-data/data"
)

// playerModel is the sum of the game's standard player model, taken from its text.
const playerModel = "f096a32bbddc15005657e624b8e53bbbd9fdcba176fefaf680b396dff172cdf7" +
	"1ede506e9123175f7da08cfcec853c2554629c0857c06820d9ac15784511122d"

// TestSoldSkinModel checks that the sums are whole and in order, so that each is found, and no other.
func TestSoldSkinModel(t *testing.T) {
	raw, err := fs.ReadFile(data.Files(), "bds/skin_models.bin")
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 || len(raw)%sha512.Size != 0 {
		t.Fatalf("%d bytes of sums", len(raw))
	}
	var last []byte
	for at := 0; at < len(raw); at += sha512.Size {
		sum := [sha512.Size]byte(raw[at:])
		if bytes.Compare(last, sum[:]) >= 0 {
			t.Fatalf("sum %d is out of order", at/sha512.Size)
		}
		last = raw[at : at+sha512.Size]
		if !data.SoldSkinModel(sum) {
			t.Fatalf("sum %d is not found", at/sha512.Size)
		}
		sum[sha512.Size-1]++
		if data.SoldSkinModel(sum) {
			t.Fatalf("a sum beside %d is found", at/sha512.Size)
		}
	}
	known, err := hex.DecodeString(playerModel)
	if err != nil {
		t.Fatal(err)
	}
	if !data.SoldSkinModel([sha512.Size]byte(known)) {
		t.Error("the standard player model is not known")
	}
	if data.SoldSkinModel(sha512.Sum512(nil)) {
		t.Error("no text at all is a model")
	}
}
