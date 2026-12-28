package twiddle

import (
	"encoding/binary"
	"math/bits"
)

const (
	loBits = 0x0101010101010101
	hiBits = 0x8080808080808080
)

func IndexNthByte(b []byte, sep byte, n int) int {
	if n <= 0 || len(b) == 0 {
		return -1
	}

	broadcast := uint64(sep) * loBits
	i := 0

	for ; i+8 <= len(b); i += 8 {
		word := binary.NativeEndian.Uint64(b[i:])

		x := word ^ broadcast

		matches := (x - loBits) &^ x & hiBits

		for matches != 0 {
			tz := bits.TrailingZeros64(matches)
			n--
			if n == 0 {
				return i + (tz >> 3)
			}
			matches &= matches - 1
		}
	}

	for ; i < len(b); i++ {
		if b[i] == sep {
			n--
			if n == 0 {
				return i
			}
		}
	}

	return -1
}
