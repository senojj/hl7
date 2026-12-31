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

package hl7

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/bits"
)

const (
	loBits = 0x0101010101010101
	hiBits = 0x8080808080808080
)

func indexNthByte(b []byte, sep byte, n int) int {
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

func GetPath(b []byte, p Path) (value []byte, ok bool, err error) {
	if b[len(b)-1] != '\r' {
		return nil, false, fmt.Errorf(
			"%w: improper termination: 0x%02X",
			ErrInvalidMessage,
			b[len(b)-1],
		)
	}

	delimiters := DefaultDelimiters()

	err = Extract(b, &delimiters)
	if err != nil {
		return nil, false, err
	}

	var occurrence uint32

	for len(b) > 2 {
		if p.segment == [3]byte{b[0], b[1], b[2]} {
			if p.occurrence == occurrence {
				break
			}
			occurrence++
		}

		idx := bytes.IndexByte(b, SegmentTerminator)
		if idx == -1 {
			return nil, false, fmt.Errorf(
				"%w: missing segment terminator",
				ErrInvalidMessage,
			)
		}
		b = b[idx+1:]
	}

	if len(b) == 0 {
		return nil, false, nil
	}

	idx := bytes.IndexByte(b, SegmentTerminator)
	segment := b[:idx]

	if len(segment) < 3 {
		return nil, false, fmt.Errorf(
			"%w: invalid segment identifier: %s",
			ErrInvalidMessage,
			segment,
		)
	}

	if p.field < 1 {
		return segment, true, nil
	}

	field := segment

	header := p.segment == [3]byte{'M', 'S', 'H'}

	fieldNum := p.field
	
	if header && fieldNum == 1 {
		return segment[3:4], true, nil
	}

	if header && fieldNum > 1 {
		fieldNum--
	}

	idx = indexNthByte(field, delimiters.Field, int(fieldNum))
	if idx == -1 {
		return nil, false, nil
	}

	field = segment[idx+1:]

	idx = bytes.IndexByte(field, delimiters.Field)
	if idx != -1 {
		field = field[:idx]
	}

	if header && fieldNum == 1 {
		return field, true, nil
	}

	repetition := field

	if p.repetition > 0 {
		idx = indexNthByte(
			repetition,
			delimiters.Repetition,
			int(p.repetition),
		)
		if idx == -1 {
			return nil, false, nil
		}
		repetition = repetition[idx+1:]
	}

	idx = bytes.IndexByte(repetition, delimiters.Repetition)
	if idx != -1 {
		repetition = repetition[:idx]
	}

	if p.component < 1 {
		return repetition, len(repetition) > 0, nil
	}

	component := repetition

	if p.component > 1 {
		idx = indexNthByte(
			component,
			delimiters.Component,
			int(p.component)-1,
		)
		if idx == -1 {
			return nil, false, nil
		}
		component = component[idx+1:]
	}

	idx = bytes.IndexByte(component, delimiters.Component)
	if idx != -1 {
		component = component[:idx]
	}

	if p.subcomponent < 1 {
		return component, len(component) > 0, nil
	}

	subcomponent := component

	if p.subcomponent > 1 {
		idx = indexNthByte(
			subcomponent,
			delimiters.Subcomponent,
			int(p.subcomponent)-1,
		)
		if idx == -1 {
			return nil, false, nil
		}
		subcomponent = subcomponent[idx+1:]
	}

	idx = bytes.IndexByte(subcomponent, delimiters.Subcomponent)
	if idx != -1 {
		subcomponent = subcomponent[:idx]
	}

	return subcomponent, len(subcomponent) > 0, nil
}

func Get(b []byte, path string) (value []byte, ok bool, err error) {
	p, err := CompilePath(path)
	if err != nil {
		return nil, false, err
	}
	return GetPath(b, p)
}

func GetString(b []byte, path string) (value string, ok bool, err error) {
	val, ok, err := Get(b, path)
	if !ok {
		return "", false, err
	}
	return string(val), true, err
}
