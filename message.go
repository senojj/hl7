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
	"slices"
)

const ones = uint64(0x0101010101010101)

type counter struct {
	car uint64
	fld uint64
	rep uint64
	cmp uint64
	sub uint64
}

func match(word, broadcast uint64) uint64 {
	x := word ^ broadcast
	return (x - ones) &^ x & 0x8080808080808080
}

func count(b []byte, delims Delimiters) uint32 {
	n := len(b)
	if n <= 8 {
		return 0
	}

	c := counter{
		car: ones * uint64(SegmentTerminator),
		fld: ones * uint64(delims.Field),
		rep: ones * uint64(delims.Repetition),
		cmp: ones * uint64(delims.Component),
		sub: ones * uint64(delims.Subcomponent),
	}
	
	if b[n-1] == SegmentTerminator {
		n--
	}

	ctr := uint32(4)
	i := indexNthByte(b, delims.Field, 2) 
	if i == -1 {
		return ctr
	}
	i++

	for i+8 <= n {
		word := binary.LittleEndian.Uint64(b[i:])
		
		hits := match(word, c.car) |
				match(word, c.fld) |
				match(word, c.rep) |
				match(word, c.cmp) |
				match(word, c.sub)

		ctr += uint32(bits.OnesCount64(hits))
		i += 8
	}

	for ; i < n; i++ {
		word := uint64(b[i]) * ones
		if (match(word, c.car) |
			match(word, c.fld) |
			match(word, c.rep) |
			match(word, c.cmp) |
			match(word, c.sub)) != 0 {
			ctr++
		}
	}
	
	return ctr
}

func pack(start, end uint32) uint64 {
	return uint64(start) | (uint64(end) << 32)
}

func unpack(n uint64) (start, end uint32) {
	return uint32(n), uint32(n >> 32)
}

type noCopy struct{}

func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}

type Message struct {
	_        noCopy // causes go vet to flag accidental copies.
	raw      []byte
	children []uint64
	offsets  []uint32
}

func parse(b []byte, m *Message) error {
	if b[len(b)-1] != SegmentTerminator {
		return fmt.Errorf(
			"%w: improper termination: 0x%02x",
			ErrInvalidMessage,
			b[len(b)-1],
		)
	}

	delimiters := DefaultDelimiters()

	err := Extract(b, &delimiters)
	if err != nil {
		return err
	}

	m.raw = append(m.raw, b...)

	size := count(b, delimiters)

	m.children = slices.Grow(m.children, int(size))
	m.offsets = slices.Grow(m.offsets, int(size+1))

	m.children = append(
		m.children,
		pack(0, uint32(len(b))),
	)
	m.offsets = append(m.offsets, 1)

	cursor := uint32(0)
	for segment := range bytes.SplitSeq(b, []byte{SegmentTerminator}) {
		segmentLen := uint32(len(segment))
		if segmentLen > 0 {
			m.children = append(
				m.children,
				pack(cursor, cursor+segmentLen),
			)
		}
		cursor += segmentLen + 1
	}

	levels := [4][]byte{
		[]byte{delimiters.Field},
		[]byte{delimiters.Repetition},
		[]byte{delimiters.Component},
		[]byte{delimiters.Subcomponent},
	}

	levelStart := uint32(1)
	levelEnd := uint32(len(m.children))

	for i, lvl := range levels {
		for parentIdx := levelStart; parentIdx < levelEnd; parentIdx++ {
			m.offsets = append(m.offsets, uint32(len(m.children)))

			pStart, pEnd := unpack(m.children[parentIdx])
			parentBytes := b[pStart:pEnd]

			if i == 1 && parentIdx == m.offsets[1]+1 {
				segStart, _ := unpack(m.children[1])
				if bytes.Equal(b[segStart:segStart+3], []byte("MSH")) {
					m.children = append(
						m.children,
						pack(pStart, pEnd),
					)
					continue
				}
			}

			elemCursor := pStart
			for piece := range bytes.SplitSeq(parentBytes, lvl) {
				pieceLen := uint32(len(piece))
				m.children = append(
					m.children,
					pack(elemCursor, elemCursor+pieceLen),
				)
				elemCursor += pieceLen + 1
			}
		}
		levelStart = levelEnd
		levelEnd = uint32(len(m.children))
	}

	totalNodes := uint32(len(m.children))
	for uint32(len(m.offsets)) <= totalNodes {
		m.offsets = append(m.offsets, totalNodes)
	}

	return nil
}

func Parse(b []byte) (*Message, error) {
	var m Message
	err := parse(b, &m)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (m *Message) Reset(b []byte) error {
	m.raw = m.raw[:0]
	m.children = m.children[:0]
	m.offsets = m.offsets[:0]
	return parse(b, m)
}
