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

import "fmt"

const SegmentTerminator byte = '\r'

type Delimiters struct {
	Field        byte // MSH-1, default '|'
	Component    byte // MSH-2 position 1, default '^'
	Repetition   byte // MSH-2 position 2, default '~'
	Escape       byte // MSH-2 position 3, default '\'
	Subcomponent byte // MSH-2 position 4, default '&'
	Truncation   byte // MSH-2 position 5, default '#'
}

func DefaultDelimiters() Delimiters {
	return Delimiters{
		Field:        '|',
		Component:    '^',
		Repetition:   '~',
		Escape:       '\\',
		Subcomponent: '&',
		Truncation:   '#',
	}
}

func ExtractDelimiters(data []byte, delimiters *Delimiters) error {
	const minLength int = 9

	if len(data) < minLength {
		return fmt.Errorf(
			"%w: short length: %d",
			ErrInvalidMessage,
			len(data),
		)
	}

	p := (*[minLength]byte)(data)

	if string(p[:3]) != "MSH" {
		return fmt.Errorf("%w: missing MSH segment", ErrInvalidMessage)
	}

	if p[3] == p[4] || p[3] == p[5] || p[3] == p[6] || p[3] == p[7] ||
		p[4] == p[5] || p[4] == p[6] || p[4] == p[7] ||
		p[5] == p[6] || p[5] == p[7] ||
		p[6] == p[7] {
		return fmt.Errorf(
			"%w: duplicate delimiters",
			ErrInvalidDelimiters,
		)
	}

	if p[8] != p[3] && p[8] != SegmentTerminator {
		if p[3] == p[8] || p[4] == p[8] || p[5] == p[8] ||
			p[6] == p[8] || p[7] == p[8] {
			return fmt.Errorf(
				"%w: duplicate delimiters",
				ErrInvalidDelimiters,
			)
		}
		delimiters.Truncation = p[8]
	}

	delimiters.Field = p[3]
	delimiters.Component = p[4]
	delimiters.Repetition = p[5]
	delimiters.Escape = p[6]
	delimiters.Subcomponent = p[7]

	return nil
}
