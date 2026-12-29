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

	"github.com/senojj/hl7/internal/twiddle"
)

func GetPath(b []byte, p Path) (value []byte, ok bool, err error) {
	if b[len(b)-1] != '\r' {
		return nil, false, fmt.Errorf(
			"%w: improper termination: 0x%02X",
			ErrInvalidMessage,
			b[len(b)-1],
		)
	}

	delimiters := DefaultDelimiters()

	err = ExtractDelimiters(b, &delimiters)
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

	idx = twiddle.IndexNthByte(field, delimiters.Field, int(p.field))
	if idx == -1 {
		return nil, false, nil
	}
	field = segment[idx+1:]

	idx = bytes.IndexByte(field, delimiters.Field)
	if idx != -1 {
		field = field[:idx]
	}

	repetition := field

	if p.repetition > 0 {
		idx = twiddle.IndexNthByte(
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
		idx = twiddle.IndexNthByte(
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
		idx = twiddle.IndexNthByte(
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
