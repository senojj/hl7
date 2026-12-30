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

package hl7_test

import (
	"testing"

	"github.com/senojj/hl7"
)

func TestDefaultDelimiters(t *testing.T) {
	t.Parallel()

	got := hl7.DefaultDelimiters()
	want := hl7.Delimiters{
		Field:        '|',
		Component:    '^',
		Repetition:   '~',
		Escape:       '\\',
		Subcomponent: '&',
		Truncation:   '#',
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestExtract(t *testing.T) {
	t.Parallel()

	t.Run("Valid", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name string
			in   []byte
			want hl7.Delimiters
		}{
			{
				name: "standard",
				in:   []byte("MSH|^~\\&#|rest\r"),
				want: hl7.DefaultDelimiters(),
			},
			{
				name: "minimum length",
				in:   []byte("MSH|^~\\&\r"),
				want: hl7.DefaultDelimiters(),
			},
			{
				name: "custom delimiters",
				in:   []byte("MSH!@#%$|!rest\r"),
				want: hl7.Delimiters{
					Field:        '!',
					Component:    '@',
					Repetition:   '#',
					Escape:       '%',
					Subcomponent: '$',
					Truncation:   '|',
				},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				got := hl7.DefaultDelimiters()

				err := hl7.Extract(tt.in, &got)
				if err != nil {
					t.Fatalf("error = %v, want nil", err)
				}

				if got != tt.want {
					t.Fatalf(
						"got wrong delimiters: %v, want %v",
						got,
						tt.want,
					)
				}
			})
		}
	})

	t.Run("Invalid", func(t *testing.T) {
		t.Parallel()

		tests := []struct {
			name string
			in   []byte
		}{
			{
				name: "nil",
				in:   nil,
			},
			{
				name: "too short",
				in:   []byte("MSH|^~\r"),
			},
			{
				name: "wrong segment",
				in:   []byte("PID|^~\\&\r"),
			},
			{
				name: "duplicate delimiter",
				in:   []byte("MSH||~\\&\r"),
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				t.Parallel()

				got := hl7.DefaultDelimiters()

				err := hl7.Extract(tt.in, &got)
				if err == nil {
					t.Fatalf("expected error, got nil; delimiters: %#v", got)
				}
			})
		}
	})
}
