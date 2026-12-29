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
	"github.com/senojj/hl7/internal/node"
)

func (m *Message) GetPath(p Path) (value []byte, ok bool) {
	var segment []byte
	n := p.occurrence + 1
	i := m.offsets[0]

	for ; i < m.offsets[1]; i++ {
		segStart, segEnd, _ := node.Unpack(m.children[i])
		segment = m.raw[segStart:segEnd]
		if p.segment == [3]byte{segment[0], segment[1], segment[2]} {
			n--
			if n == 0 {
				break
			}
		}
	}

	if n > 0 {
		return nil, false
	}

	if p.field < 1 {
		return segment, len(segment) > 0
	}

	fieldStart := m.offsets[i]
	fieldEnd := m.offsets[i+1]

	fieldIdx := fieldStart + p.field
	if fieldIdx >= fieldEnd {
		return nil, false
	}

	repStart := m.offsets[fieldIdx]
	repEnd := m.offsets[fieldIdx+1]

	repIdx := repStart + p.repetition
	if repIdx >= repEnd {
		return nil, false
	}

	if p.component < 1 {
		head, tail, _ := node.Unpack(m.children[repIdx])
		value = m.raw[head:tail]
		return value, len(value) > 0
	}

	compStart := m.offsets[repIdx]
	compEnd := m.offsets[repIdx+1]

	compIdx := compStart + (p.component - 1)
	if compIdx >= compEnd {
		return nil, false
	}

	if p.subcomponent < 1 {
		head, tail, _ := node.Unpack(m.children[compIdx])
		value = m.raw[head:tail]
		return value, len(value) > 0
	}

	subcompStart := m.offsets[compIdx]
	subcompEnd := m.offsets[compIdx+1]

	subcompIdx := subcompStart + (p.subcomponent - 1)
	if subcompIdx >= subcompEnd {
		return nil, false
	}

	head, tail, _ := node.Unpack(m.children[subcompIdx])
	value = m.raw[head:tail]
	return value, len(value) > 0
}

func (m *Message) Get(path string) (value []byte, ok bool, err error) {
	p, err := CompilePath(path)
	if err != nil {
		return nil, false, err
	}
	value, ok = m.GetPath(p)
	return value, ok, nil
}


func (m *Message) GetString(path string) (value string, ok bool, err error) {
	val, ok, err := m.Get(path)
	if !ok || err != nil {
		return "", ok, err	
	}
	return string(val), ok, err
}
