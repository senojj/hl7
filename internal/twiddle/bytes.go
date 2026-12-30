// Copyright 2026 Joshua Jones <joshua.jones.software@gmail.com>
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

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
