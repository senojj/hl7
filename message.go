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

	if b[n-1] == SegmentTerminator {
		n--
	}

	ctr := uint32(10)
	i := indexNthByte(b, delims.Field, 2)
	if i == -1 {
		return ctr
	}

	c := counter{
		car: ones * uint64(SegmentTerminator),
		fld: ones * uint64(delims.Field),
		rep: ones * uint64(delims.Repetition),
		cmp: ones * uint64(delims.Component),
		sub: ones * uint64(delims.Subcomponent),
	}

	for i+8 <= n {
		word := binary.LittleEndian.Uint64(b[i:])

		car := uint32(bits.OnesCount64(match(word, c.car)))
		fld := uint32(bits.OnesCount64(match(word, c.fld)))
		rep := uint32(bits.OnesCount64(match(word, c.rep)))
		cmp := uint32(bits.OnesCount64(match(word, c.cmp)))
		sub := uint32(bits.OnesCount64(match(word, c.sub)))

		ctr += car + fld*4 + rep*3 + cmp*2 + sub

		i += 8
	}

	for ; i < n; i++ {
		word := uint64(b[i]) * ones
		if match(word, c.car) != 0 {
			ctr += 1
		} else if match(word, c.fld) != 0 {
			ctr += 4
		} else if match(word, c.rep) != 0 {
			ctr += 3
		} else if match(word, c.cmp) != 0 {
			ctr += 2
		} else if match(word, c.sub) != 0 {
			ctr += 1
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
	n := len(b)

	if n == 0 || b[n-1] != SegmentTerminator {
		return fmt.Errorf(
			"%w: improper termination: 0x%02x",
			ErrInvalidMessage,
			b[n-1],
		)
	}

	delimiters := DefaultDelimiters()

	err := Extract(b, &delimiters)
	if err != nil {
		return err
	}

	m.raw = b

	size := count(b, delimiters)

	if cap(m.children) < int(size) {
		m.children = make([]uint64, size)
	} else {
		m.children = m.children[:size]
	}

	if cap(m.offsets) < int(size+1) {
		m.offsets = make([]uint32, size+1)
	} else {
		m.offsets = m.offsets[:size+1]
	}

	children := m.children
	offsets := m.offsets

	body := b[:n-1]
	bodyLen := uint32(len(body))

	children[0] = pack(0, uint32(n))
	offsets[0] = 1

	child := uint32(1)
	offset := uint32(1)

	cursor := uint32(0)
	for {
		rel := bytes.IndexByte(body[cursor:], SegmentTerminator)
		if rel == -1 {
			children[child] = pack(cursor, bodyLen)
			child++
			break
		}
		end := cursor + uint32(rel)
		children[child] = pack(cursor, end)
		child++
		cursor = end + 1
	}

	segmentEnd := child
	offsets[offset] = segmentEnd
	offset++

	_, mshEnd := unpack(children[1])
	fld := delimiters.Field

	children[child] = pack(3, 4)
	child++

	msh2End := indexNthByte(body[:mshEnd], fld, 2)
	if msh2End == -1 {
		msh2End = int(mshEnd)
	}
	if msh2End > 4 {
		children[child] = pack(4, uint32(msh2End))
		child++
	}
	if uint32(msh2End) < mshEnd {
		c := uint32(msh2End) + 1
		for {
			rel := bytes.IndexByte(body[c:mshEnd], fld)
			if rel == -1 {
				children[child] = pack(c, mshEnd)
				child++
				break
			}
			end := c + uint32(rel)
			children[child] = pack(c, end)
			child++
			c = end + 1
		}
	}

	delims := [4]byte{
		delimiters.Field,
		delimiters.Repetition,
		delimiters.Component,
		delimiters.Subcomponent,
	}

	parentIdx := uint32(2)
	levelEnd := segmentEnd

	for lvlIdx := 0; lvlIdx < 4; lvlIdx++ {
		delim := delims[lvlIdx]

		for ; parentIdx < levelEnd; parentIdx++ {
			offsets[offset] = child
			offset++

			pStart, pEnd := unpack(children[parentIdx])

			if pStart == 4 {
				// Parent begins MSH-2
				children[child] = pack(pStart, pEnd)
				child++
				continue
			}

			if pStart == pEnd {
				children[child] = pack(pStart, pEnd)
				child++
				continue
			}

			var c uint32
			if delim == fld {
				c = uint32(bytes.IndexByte(body[pStart:pEnd], fld) + 1)
			}
			c += pStart
			for {
				rel := bytes.IndexByte(body[c:pEnd], delim)
				if rel == -1 {
					children[child] = pack(c, pEnd)
					child++
					break
				}
				end := c + uint32(rel)
				children[child] = pack(c, end)
				child++
				c = end + 1
			}
		}

		parentIdx = levelEnd
		levelEnd = child
	}

	for offset <= child {
		offsets[offset] = child
		offset++
	}

	return nil
}

// Parse parses an HL7v2 message and returns, if successful, a [Message] object
// that can be used to perform multiple fast lookups over the same data.
//
// Parsing a message can be slower than running ad-hoc lookups on the data, so
// the benefits of parsing are usually realized when many lookups will be run
// over the same data. When only running a small number of lookups on the data,
// first consider using the [GetPath] function.
//
// The returned message does not take ownership of or copy the data from b. All
// lookups on the message return a slice into b. The message never alters the
// data of b, and is only valid for the lifetime of b.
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
