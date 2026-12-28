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
	"fmt"

	"github.com/senojj/hl7/internal/node"
)

type Message struct {
	raw      []byte
	children []uint64
	offsets  []uint32
}

func Parse(b []byte) (*Message, error) {
	if b[len(b)-1] != SegmentTerminator {
		return nil, fmt.Errorf(
			"%w: improper termination: 0x%02x",
			ErrInvalidMessage,
			b[len(b)-1],
		)
	}

	delimiters := DefaultDelimiters()

	err := ExtractDelimiters(b, &delimiters)
	if err != nil {
		return nil, err
	}

	var m Message
	m.raw = b

	m.children = append(
		m.children,
		node.Pack(0, uint32(len(b)), node.Message),
	)
	m.offsets = append(m.offsets, 1)

	cursor := uint32(0)
	for segment := range bytes.SplitSeq(b, []byte{SegmentTerminator}) {
		segmentLen := uint32(len(segment))
		if segmentLen > 0 {
			m.children = append(
				m.children,
				node.Pack(cursor, cursor+segmentLen, node.Segment),
			)
		}
		cursor += segmentLen + 1
	}

	levels := []struct {
		sep  []byte
		kind node.Kind
	}{
		{sep: []byte{delimiters.Field}, kind: node.Field},
		{sep: []byte{delimiters.Repetition}, kind: node.Repetition},
		{sep: []byte{delimiters.Component}, kind: node.Component},
		{sep: []byte{delimiters.Subcomponent}, kind: node.Subcomponent},
	}

	levelStart := uint32(1)
	levelEnd := uint32(len(m.children))

	for _, lvl := range levels {
		for parentIdx := levelStart; parentIdx < levelEnd; parentIdx++ {
			m.offsets = append(m.offsets, uint32(len(m.children)))

			pStart, pEnd, _ := node.Unpack(m.children[parentIdx])
			parentBytes := b[pStart:pEnd]

			if lvl.kind == node.Repetition && parentIdx == m.offsets[1]+1 {
				segStart, _, _ := node.Unpack(m.children[1])
				if bytes.Equal(b[segStart:segStart+3], []byte("MSH")) {
					m.children = append(
						m.children,
						node.Pack(pStart, pEnd, lvl.kind),
					)
					continue
				}
			}

			elemCursor := pStart
			for piece := range bytes.SplitSeq(parentBytes, lvl.sep) {
				pieceLen := uint32(len(piece))
				m.children = append(
					m.children,
					node.Pack(elemCursor, elemCursor+pieceLen, lvl.kind),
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

	return &m, nil
}

func (m *Message) QueryLocation(loc Location) ([]byte, error) {
	var segment []byte
	n := loc.occurrence + 1
	i := m.offsets[0]

	for ; i < m.offsets[1]; i++ {
		segStart, segEnd, _ := node.Unpack(m.children[i])
		segment = m.raw[segStart:segEnd]
		if loc.segment == [3]byte{segment[0], segment[1], segment[2]} {
			n--
			if n == 0 {
				break
			}
		}
	}

	if n > 0 {
		return nil, ErrNotFound
	}

	if loc.field < 1 {
		return segment, nil
	}

	fieldStart := m.offsets[i]
	fieldEnd := m.offsets[i+1]

	fieldIdx := fieldStart + loc.field
	if fieldIdx >= fieldEnd {
		return nil, ErrNotFound
	}

	repStart := m.offsets[fieldIdx]
	repEnd := m.offsets[fieldIdx+1]

	repIdx := repStart + loc.repetition
	if repIdx >= repEnd {
		return nil, ErrNotFound
	}

	if loc.component < 1 {
		head, tail, _ := node.Unpack(m.children[repIdx])
		return m.raw[head:tail], nil
	}

	compStart := m.offsets[repIdx]
	compEnd := m.offsets[repIdx+1]

	compIdx := compStart + (loc.component - 1)
	if compIdx >= compEnd {
		return nil, ErrNotFound
	}

	if loc.subcomponent < 1 {
		head, tail, _ := node.Unpack(m.children[compIdx])
		return m.raw[head:tail], nil
	}

	subcompStart := m.offsets[compIdx]
	subcompEnd := m.offsets[compIdx+1]

	subcompIdx := subcompStart + (loc.subcomponent - 1)
	if subcompIdx >= subcompEnd {
		return nil, ErrNotFound
	}

	head, tail, _ := node.Unpack(m.children[subcompIdx])
	return m.raw[head:tail], nil
}

func (m *Message) Query(location string) ([]byte, error) {
	loc, err := ParseLocation(location)
	if err != nil {
		return nil, err
	}
	return m.QueryLocation(loc)
}
