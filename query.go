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

func QueryLocation(message []byte, loc Location) ([]byte, error) {
	if message[len(message)-1] != '\r' {
		return nil, fmt.Errorf(
			"%w: improper termination: 0x%02X",
			ErrInvalidMessage,
			message[len(message)-1],
		)
	}

	delimiters := DefaultDelimiters()

	err := ExtractDelimiters(message, &delimiters)
	if err != nil {
		return nil, err
	}

	var occurrence uint32

	for len(message) > 2 {
		if loc.segment == [3]byte{message[0], message[1], message[2]} {
			if loc.occurrence == occurrence {
				break
			}
			occurrence++
		}

		idx := bytes.IndexByte(message, SegmentTerminator)
		if idx == -1 {
			return nil, fmt.Errorf(
				"%w: missing segment terminator",
				ErrInvalidMessage,
			)
		}
		message = message[idx+1:]
	}

	if len(message) == 0 {
		return nil, ErrNotFound
	}

	idx := bytes.IndexByte(message, SegmentTerminator)
	segment := message[:idx]

	if len(segment) < 3 {
		return nil, fmt.Errorf(
			"%w: invalid segment identifier: %s",
			ErrInvalidMessage,
			segment,
		)
	}

	if loc.field < 1 {
		return segment, nil
	}

	field := segment

	idx = twiddle.IndexNthByte(field, delimiters.Field, int(loc.field))
	if idx == -1 {
		return nil, ErrNotFound
	}
	field = segment[idx+1:]

	idx = bytes.IndexByte(field, delimiters.Field)
	if idx != -1 {
		field = field[:idx]
	}

	repetition := field

	if loc.repetition > 0 {
		idx = twiddle.IndexNthByte(
			repetition,
			delimiters.Repetition,
			int(loc.repetition),
		)
		if idx == -1 {
			return nil, ErrNotFound
		}
		repetition = repetition[idx+1:]
	}

	idx = bytes.IndexByte(repetition, delimiters.Repetition)
	if idx != -1 {
		repetition = repetition[:idx]
	}

	if loc.component < 1 {
		return repetition, nil
	}

	component := repetition

	if loc.component > 1 {
		idx = twiddle.IndexNthByte(
			component,
			delimiters.Component,
			int(loc.component)-1,
		)
		if idx == -1 {
			return nil, ErrNotFound
		}
		component = component[idx+1:]
	}

	idx = bytes.IndexByte(component, delimiters.Component)
	if idx != -1 {
		component = component[:idx]
	}

	if loc.subcomponent < 1 {
		return component, nil
	}

	subcomponent := component

	if loc.subcomponent > 1 {
		idx = twiddle.IndexNthByte(
			subcomponent,
			delimiters.Subcomponent,
			int(loc.subcomponent)-1,
		)
		if idx == -1 {
			return nil, ErrNotFound
		}
		subcomponent = subcomponent[idx+1:]
	}

	idx = bytes.IndexByte(subcomponent, delimiters.Subcomponent)
	if idx != -1 {
		subcomponent = subcomponent[:idx]
	}

	return subcomponent, nil
}

func Query(message []byte, location string) ([]byte, error) {
	loc, err := ParseLocation(location)
	if err != nil {
		return nil, err
	}
	return QueryLocation(message, loc)
}
