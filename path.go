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

	"strconv"
	"strings"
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

type Path struct {
	segment      [3]byte
	occurrence   uint32
	field        uint32
	repetition   uint32
	component    uint32
	subcomponent uint32
}

func validate(p *Path) error {
	var on uint8
	if p.subcomponent > 0 {
		on |= 1 << 0
	}
	if p.component > 0 {
		on |= 1 << 1
	}
	if p.field > 0 {
		on |= 1 << 2
	}

	switch on {
	case 1, 2, 3, 5:
		return fmt.Errorf(
			"%w: non-zero index proceeds zero index",
			ErrInvalidPath,
		)
	}

	if p.repetition > 0 && p.field == 0 {
		return fmt.Errorf(
			"%w: zero index does not repeat",
			ErrInvalidPath,
		)
	}

	if p.segment == [3]byte{'M', 'S', 'H'} {
		if p.occurrence > 0 {
			return fmt.Errorf("%w: MSH occurs only once", ErrInvalidPath)
		}

		if p.field > 0 && p.field < 3 {
			if p.repetition > 0 {
				return fmt.Errorf(
					"%w: MSH-%d does not repeat",
					ErrInvalidPath,
					p.field,
				)
			}

			if p.component > 0 {
				return fmt.Errorf(
					"%w: MSH-%d has no components",
					ErrInvalidPath,
					p.field,
				)
			}

			if p.subcomponent > 0 {
				return fmt.Errorf(
					"%w: MSH-%d has no subcomponents",
					ErrInvalidPath,
					p.field,
				)
			}
		}
	}

	return nil
}

// String returns the text representation of the path.
func (p *Path) String() string {
	var builder strings.Builder
	var buf [10]byte

	builder.WriteString(string(p.segment[:]))
	if p.occurrence > 0 {
		builder.WriteByte('(')
		builder.Write(strconv.AppendUint(buf[:0], uint64(p.occurrence), 10))
		builder.WriteByte(')')
	}
	if p.field > 0 {
		builder.WriteByte('-')
		builder.Write(strconv.AppendUint(buf[:0], uint64(p.field), 10))
	}
	if p.repetition > 0 {
		builder.WriteByte('(')
		builder.Write(strconv.AppendUint(buf[:0], uint64(p.repetition), 10))
		builder.WriteByte(')')
	}
	if p.component > 0 {
		builder.WriteByte('-')
		builder.Write(strconv.AppendUint(buf[:0], uint64(p.component), 10))
	}
	if p.subcomponent > 0 {
		builder.WriteByte('-')
		builder.Write(strconv.AppendUint(buf[:0], uint64(p.subcomponent), 10))
	}
	return builder.String()
}

func alphaNumeric(b uint8) bool {
	return (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

const maxNumber uint32 = math.MaxUint32 / 10

// CompilePath parses a terser-style path string into a [Path], if successful.
//
// Examples are:
//
//	Segment: "OBX"
//	Second Segment Occurrence: "OBX(1)"
//	Third Field: "PID-3"
//	Fourth Repetition: "PID-5(3)"
//	Fourth Component: "ORU-3-4"
//	Second Subcomponent: "PID-5-4-2"
//
// Zero-value indices cannot precede a non-zero-value index, except for
// occurrence and repetition indices. For example, the following paths are not
// valid:
//
//	"OBX-0-1-1"
//	"ORU-1-0-1"
//
// However, trailing zero-value indices are valid.
func CompilePath(s string) (Path, error) {
	var p Path
	if len(s) < 3 {
		return Path{}, fmt.Errorf(
			"%w: value length too short: %d",
			ErrInvalidPath,
			len(s),
		)
	}

	if !alphaNumeric(s[0]) || !alphaNumeric(s[1]) || !alphaNumeric(s[2]) {
		return Path{}, fmt.Errorf(
			"%w: invalid byte in segment id: %x %x %x",
			ErrInvalidPath,
			s[0],
			s[1],
			s[2],
		)
	}

	p.segment = [3]byte{s[0], s[1], s[2]}

	state := segment
	var num uint32
	var hasDigits bool

	for i := 3; i < len(s); i++ {
		c := s[i]

		if c >= '0' && c <= '9' {
			if state&(occurrence|field|repetition|component|subcomponent) == 0 {
				return Path{}, fmt.Errorf(
					"%w: invalid state: 0x%02X, 0x%02X",
					ErrInvalidPath,
					state>>8,
					uint8(state),
				)
			}
			if num > maxNumber {
				return Path{}, fmt.Errorf(
					"%w: number overflow %d",
					ErrInvalidPath,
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
				return Path{}, fmt.Errorf(
					"%w: empty occurrence",
					ErrInvalidPath,
				)
			}
			p.occurrence = num
			num, hasDigits = 0, false
			state = segmentDone

		case segmentDoneEnd:
			state = field

		case fieldEnd:
			if !hasDigits {
				return Path{}, fmt.Errorf(
					"%w: empty field",
					ErrInvalidPath,
				)
			}
			p.field = num
			num, hasDigits = 0, false
			state = component

		case repetitionOpen:
			if !hasDigits {
				return Path{}, fmt.Errorf(
					"%w: empty field",
					ErrInvalidPath,
				)
			}
			p.field = num
			num, hasDigits = 0, false
			state = repetition

		case repetitionClose:
			if !hasDigits {
				return Path{}, fmt.Errorf(
					"%w: empty repetition",
					ErrInvalidPath,
				)
			}
			p.repetition = num
			num, hasDigits = 0, false
			state = fieldDone

		case fieldDoneEnd:
			state = component

		case componentEnd:
			if !hasDigits {
				return Path{}, fmt.Errorf(
					"%w: empty component",
					ErrInvalidPath,
				)
			}
			p.component = num
			num, hasDigits = 0, false
			state = subcomponent

		default:
			return Path{}, fmt.Errorf(
				"%w: invalid state: 0x%02X, 0x%02X",
				ErrInvalidPath,
				state>>8,
				uint8(state),
			)
		}
	}

	switch state {
	case segment, segmentDone, fieldDone:
		err := validate(&p)
		if err != nil {
			return Path{}, err
		}
		return p, nil

	case field:
		if !hasDigits {
			return Path{}, fmt.Errorf(
				"%w: empty field",
				ErrInvalidPath,
			)
		}
		p.field = num

	case component:
		if !hasDigits {
			return Path{}, fmt.Errorf(
				"%w: empty component",
				ErrInvalidPath,
			)
		}
		p.component = num

	case subcomponent:
		if !hasDigits {
			return Path{}, fmt.Errorf(
				"%w: empty subcomponent",
				ErrInvalidPath,
			)
		}
		p.subcomponent = num

	default:
		return Path{}, fmt.Errorf(
			"%w: invalid state: 0x%02X, 0x%02X",
			ErrInvalidPath,
			state>>8,
			uint8(state),
		)
	}

	err := validate(&p)
	if err != nil {
		return Path{}, err
	}
	return p, nil
}

// MustCompilePath is like [CompilePath] but panics if the path cannot be
// parsed. It simplifies safe initialization of global variables holding
// compiled paths.
func MustCompilePath(path string) Path {
	p, err := CompilePath(path)
	if err != nil {
		panic(err)
	}
	return p
}
