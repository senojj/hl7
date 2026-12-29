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

func parse(b []byte, m *Message) error {
	if b[len(b)-1] != SegmentTerminator {
		return fmt.Errorf(
			"%w: improper termination: 0x%02x",
			ErrInvalidMessage,
			b[len(b)-1],
		)
	}

	delimiters := DefaultDelimiters()

	err := ExtractDelimiters(b, &delimiters)
	if err != nil {
		return err
	}

	m.raw = append(m.raw, b...)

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
