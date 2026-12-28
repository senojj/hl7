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
	"fmt"
	"math"
)

const (
	segment uint16 = 1 << (iota + 8)
	occurrence
	segmentDone
	field
	repetition
	fieldDone
	component
	subcomponent
)

const (
	segmentEnd      uint16 = segment | '-'
	occurrenceOpen  uint16 = segment | '('
	occurrenceClose uint16 = occurrence | ')'
	segmentDoneEnd  uint16 = segmentDone | '-'
	fieldEnd        uint16 = field | '-'
	repetitionOpen  uint16 = field | '('
	repetitionClose uint16 = repetition | ')'
	fieldDoneEnd    uint16 = fieldDone | '-'
	componentEnd    uint16 = component | '-'
)

type Location struct {
	segment      [3]byte
	occurrence   uint32
	field        uint32
	repetition   uint32
	component    uint32
	subcomponent uint32
}

func alphaNumeric(b uint8) bool {
	return (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

const maxNumber uint32 = math.MaxUint32 / 10

// ParseLocation parses a terser-style Location string such as
// "PID-5(1)-2-3" into a Location.
func ParseLocation(s string) (Location, error) {
	var loc Location
	if len(s) < 3 {
		return loc, fmt.Errorf(
			"%w: value length too short: %d",
			ErrInvalidLocation,
			len(s),
		)
	}

	if !alphaNumeric(s[0]) || !alphaNumeric(s[1]) || !alphaNumeric(s[2]) {
		return loc, fmt.Errorf(
			"%w: invalid byte in segment id: %x %x %x",
			ErrInvalidLocation,
			s[0],
			s[1],
			s[2],
		)
	}

	loc.segment = [3]byte{s[0], s[1], s[2]}

	state := segment
	var num uint32
	var hasDigits bool

	for i := 3; i < len(s); i++ {
		c := s[i]

		if c >= '0' && c <= '9' {
			if state&(occurrence|field|repetition|component|subcomponent) == 0 {
				return Location{}, fmt.Errorf(
					"%w: invalid state: 0x%02X, 0x%02X",
					ErrInvalidLocation,
					state>>8,
					uint8(state),
				)
			}
			if num > maxNumber {
				return Location{}, fmt.Errorf(
					"%w: number overflow %d",
					ErrInvalidLocation,
					num,
				)
			}
			num = num*10 + uint32(c-'0')
			hasDigits = true
			continue
		}

		switch state | uint16(c) {
		case segmentEnd:
			state = field

		case occurrenceOpen:
			state = occurrence

		case occurrenceClose:
			if !hasDigits {
				return Location{}, fmt.Errorf(
					"%w: empty occurrence",
					ErrInvalidLocation,
				)
			}
			loc.occurrence = num
			num, hasDigits = 0, false
			state = segmentDone

		case segmentDoneEnd:
			state = field

		case fieldEnd:
			if !hasDigits {
				return Location{}, fmt.Errorf(
					"%w: empty field",
					ErrInvalidLocation,
				)
			}
			loc.field = num
			num, hasDigits = 0, false
			state = component

		case repetitionOpen:
			if !hasDigits {
				return Location{}, fmt.Errorf(
					"%w: empty field",
					ErrInvalidLocation,
				)
			}
			loc.field = num
			num, hasDigits = 0, false
			state = repetition

		case repetitionClose:
			if !hasDigits {
				return Location{}, fmt.Errorf(
					"%w: empty repetition",
					ErrInvalidLocation,
				)
			}
			loc.repetition = num
			num, hasDigits = 0, false
			state = fieldDone

		case fieldDoneEnd:
			state = component

		case componentEnd:
			if !hasDigits {
				return Location{}, fmt.Errorf(
					"%w: empty component",
					ErrInvalidLocation,
				)
			}
			loc.component = num
			num, hasDigits = 0, false
			state = subcomponent

		default:
			return Location{}, fmt.Errorf(
				"%w: invalid state: 0x%02X, 0x%02X",
				ErrInvalidLocation,
				state>>8,
				uint8(state),
			)
		}
	}

	switch state {
	case segment, segmentDone, fieldDone:
		return loc, nil

	case field:
		if !hasDigits {
			return Location{}, fmt.Errorf(
				"%w: empty field",
				ErrInvalidLocation,
			)
		}
		loc.field = num

	case component:
		if !hasDigits {
			return Location{}, fmt.Errorf(
				"%w: empty component",
				ErrInvalidLocation,
			)
		}
		loc.component = num

	case subcomponent:
		if !hasDigits {
			return Location{}, fmt.Errorf(
				"%w: empty subcomponent",
				ErrInvalidLocation,
			)
		}
		loc.subcomponent = num

	default:
		return Location{}, fmt.Errorf(
			"%w: invalid state: 0x%02X, 0x%02X",
			ErrInvalidLocation,
			state>>8,
			uint8(state),
		)
	}
	return loc, nil
}
