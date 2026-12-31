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
	"errors"
	"testing"
)

func TestCompilePath(t *testing.T) {
	t.Parallel()

	t.Run("Valid", func(t *testing.T) {
		t.Parallel()

		cases := []struct {
			input string
			want  Path
		}{
			{
				input: "PID",
				want:  Path{segment: [3]byte{'P', 'I', 'D'}},
			},
			{
				input: "PID-5",
				want:  Path{segment: [3]byte{'P', 'I', 'D'}, field: 5},
			},
			{
				input: "PID-5-1",
				want: Path{
					segment:   [3]byte{'P', 'I', 'D'},
					field:     5,
					component: 1,
				},
			},
			{
				input: "PID-5-1-2",
				want: Path{
					segment:      [3]byte{'P', 'I', 'D'},
					field:        5,
					component:    1,
					subcomponent: 2,
				},
			},
			{
				input: "PID(2)",
				want: Path{
					segment:    [3]byte{'P', 'I', 'D'},
					occurrence: 2,
				},
			},
			{
				input: "PID(2)-5",
				want: Path{
					segment:    [3]byte{'P', 'I', 'D'},
					occurrence: 2,
					field:      5,
				},
			},
			{
				input: "PID-5(3)",
				want: Path{
					segment:    [3]byte{'P', 'I', 'D'},
					field:      5,
					repetition: 3,
				},
			},
			{
				input: "PID-5(3)-1",
				want: Path{
					segment:    [3]byte{'P', 'I', 'D'},
					field:      5,
					repetition: 3,
					component:  1,
				},
			},
			{
				input: "PID(1)-5(2)-3-4",
				want: Path{
					segment:      [3]byte{'P', 'I', 'D'},
					occurrence:   1,
					field:        5,
					repetition:   2,
					component:    3,
					subcomponent: 4,
				},
			},
			{
				input: "MSH-9-1",
				want: Path{
					segment:   [3]byte{'M', 'S', 'H'},
					field:     9,
					component: 1,
				},
			},
			{
				input: "PID-12",
				want: Path{
					segment: [3]byte{'P', 'I', 'D'},
					field:   12,
				},
			},
			{
				input: "OBX(15)",
				want: Path{
					segment:    [3]byte{'O', 'B', 'X'},
					occurrence: 15,
				},
			},
			{
				input: "PID-3(10)",
				want: Path{
					segment:    [3]byte{'P', 'I', 'D'},
					field:      3,
					repetition: 10,
				},
			},
			{
				input: "MSH(0)-0(0)-0-0",
				want:  Path{segment: [3]byte{'M', 'S', 'H'}},
			},
		}

		for _, tc := range cases {
			t.Run(tc.input, func(t *testing.T) {
				t.Parallel()

				got, err := CompilePath(tc.input)
				if err != nil {
					t.Fatalf("CompilePath(%q) returned error: %v", tc.input, err)
				}
				if got != tc.want {
					t.Errorf(
						"CompilePath(%q) = %#v, want %#v",
						tc.input,
						got,
						tc.want,
					)
				}
			})
		}
	})

	t.Run("Invalid", func(t *testing.T) {
		t.Parallel()

		cases := []string{
			"",
			"P",
			"PI",
			"PID-",
			"PID-5-",
			"PID--5",
			"PI-D",
			"PID(2",
			"PID2)",
			"PID()",
			"PID-5()",
			"PID-0(1)",
			"PID(a)",
			"PID-5(a)",
			"PID-a",
			"PID-5-a",
			"PID-5-1-a",
			"PID-5-1-2-3",
			"PID-0-0-1",
			"PID-0-1-0",
			"PID-0-1-1",
			"PID-1-0-1",
			"PID-5(2)(3)",
			"PID(2)(3)",
			"PID((2))",
			"PID(2-3)",
			"PI(2)D",
			"PID-5)",
			"PID-5-1-2(3)",
			"PID-5*",
			"PID-1 2",
			"🙀🙀🙀",
			"OBR(9🙀)",
			"OBR-9🙀",
			"OBR-1(9🙀)",
			"OBR-1-9🙀",
			"OBR-4-2-9🙀",
			"MSH(1)",
			"MSH-1(1)",
			"MSH-1-1",
			"MSH-1-1-1",
			"MSH-2(1)",
			"MSH-2-1",
			"MSH-2-1-1",
		}

		for _, tc := range cases {
			t.Run(tc, func(t *testing.T) {
				t.Parallel()

				path, err := CompilePath(tc)
				if !errors.Is(err, ErrInvalidPath) {
					t.Errorf(
						"expected InvalidPath error, got: %v with: %s",
						err,
						path.String(),
					)
				}
			})
		}
	})
}
