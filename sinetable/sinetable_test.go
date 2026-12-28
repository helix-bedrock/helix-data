package sinetable

import (
	"encoding/binary"
	"hash/crc32"
	"math"
	"testing"
)

// TestTable checks every entry against the table read from a running BDS
// 1.26.70, by checksum.
func TestTable(t *testing.T) {
	b := make([]byte, 0, 4*Size)
	for _, v := range table {
		b = binary.LittleEndian.AppendUint32(b, math.Float32bits(v))
	}
	if sum := crc32.ChecksumIEEE(b); sum != 0x067695bb {
		t.Errorf("sine table checksum %08x, want 067695bb", sum)
	}
}
