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
	"bytes"
	"errors"
	"testing"

	"github.com/senojj/hl7"
)

func TestGetPath(t *testing.T) {
	t.Parallel()

	t.Run("Found", func(t *testing.T) {
		t.Parallel()

		cases := []struct {
			path hl7.Path
			want []byte
		}{
			{
				path: hl7.MustCompilePath("MSH-1"),
				want: []byte("|"),
			},
			{
				path: hl7.MustCompilePath("MSH-2"),
				want: []byte("^~\\&"),
			},
			{
				path: hl7.MustCompilePath("OBR-0"),
				want: []byte(
					"OBR|1|ORD1001|FIL2001|80053^COMPREHENSIVE METABOLIC PAN" +
						"EL^LN|||20261222193000",
				),
			},
			{
				path: hl7.MustCompilePath("OBR"),
				want: []byte(
					"OBR|1|ORD1001|FIL2001|80053^COMPREHENSIVE METABOLIC PA" +
						"NEL^LN|||20261222193000",
				),
			},
			{
				path: hl7.MustCompilePath("OBR-1"),
				want: []byte("1"),
			},
			{
				path: hl7.MustCompilePath("OBR-2"),
				want: []byte("ORD1001"),
			},
			{
				path: hl7.MustCompilePath("OBR-3"),
				want: []byte("FIL2001"),
			},
			{
				path: hl7.MustCompilePath("OBR-4"),
				want: []byte("80053^COMPREHENSIVE METABOLIC PANEL^LN"),
			},
			{
				path: hl7.MustCompilePath("OBR-4-1"),
				want: []byte("80053"),
			},
			{
				path: hl7.MustCompilePath("OBR-4-2"),
				want: []byte("COMPREHENSIVE METABOLIC PANEL"),
			},
			{
				path: hl7.MustCompilePath("OBR-4-3"),
				want: []byte("LN"),
			},
			{
				path: hl7.MustCompilePath("OBR-5"),
				want: []byte(""),
			},
			{
				path: hl7.MustCompilePath("OBR-6"),
				want: []byte(""),
			},
			{
				path: hl7.MustCompilePath("OBR-7"),
				want: []byte("20261222193000"),
			},
			{
				path: hl7.MustCompilePath("OBR(0)-1(0)-1-1"),
				want: []byte("1"),
			},
			{
				path: hl7.MustCompilePath("OBX(1)"),
				want: []byte(
					"OBX|2|TX|8251-1^COMMENT^LN|1|Sample hemolyzed \\F\\" +
						" clotted; range is 70\\S\\110 mg\\T\\dL \\R\\" +
						" repeat\\E\\retest advised.||||||F",
				),
			},
			{
				path: hl7.MustCompilePath("OBX-2"),
				want: []byte("CWE"),
			},
			{
				path: hl7.MustCompilePath("OBX(1)-2"),
				want: []byte("TX"),
			},
			{
				path: hl7.MustCompilePath("PID-3(1)"),
				want: []byte("987-65-4321^^^SSA^SS"),
			},
			{
				path: hl7.MustCompilePath("PID-3(1)-4"),
				want: []byte("SSA"),
			},
			{
				path: hl7.MustCompilePath("PID-5-6"),
				want: []byte("PHD&MD"),
			},
			{
				path: hl7.MustCompilePath("PID-5-6-1"),
				want: []byte("PHD"),
			},
			{
				path: hl7.MustCompilePath("PID-5-6-2"),
				want: []byte("MD"),
			},
		}

		for _, tc := range cases {
			t.Run(tc.path.String(), func(t *testing.T) {
				t.Parallel()

				got, _, err := hl7.GetPath(golden, tc.path)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if !bytes.Equal(got, tc.want) {
					t.Errorf("expected %q, got %q", tc.want, got)
				}
			})
		}
	})

	t.Run("InvalidMessage", func(t *testing.T) {
		t.Parallel()

		cases := []struct {
			name    string
			message []byte
			path    hl7.Path
		}{
			{
				name:    "short message",
				message: []byte("M\r"),
				path:    hl7.MustCompilePath("OBR"),
			},
			{
				name:    "missing MSH",
				message: []byte("OBR|1|HELLO|WORLD\r"),
				path:    hl7.MustCompilePath("OBR-1"),
			},
			{
				name:    "missing termination",
				message: []byte("MSH|"),
				path:    hl7.MustCompilePath("MSH"),
			},
		}

		for _, tc := range cases {
			t.Run(tc.path.String(), func(t *testing.T) {
				t.Parallel()

				_, _, err := hl7.GetPath(tc.message, tc.path)
				if !errors.Is(err, hl7.ErrInvalidMessage) {
					t.Errorf("expected InvalidMessage error, got %v", err)
				}
			})
		}
	})

	t.Run("NotFound", func(t *testing.T) {
		t.Parallel()

		paths := []hl7.Path{
			hl7.MustCompilePath("FFF"),
			hl7.MustCompilePath("OBR(99)"),
			hl7.MustCompilePath("OBR-99"),
			hl7.MustCompilePath("OBR-1(99)"),
			hl7.MustCompilePath("OBR-1-99"),
			hl7.MustCompilePath("OBR-4-2-99"),
		}

		for _, path := range paths {
			t.Run(path.String(), func(t *testing.T) {
				t.Parallel()

				val, ok, err := hl7.GetPath(golden, path)
				if err != nil {
					t.Errorf("unexpected error, got %v", err)
				}
				if ok {
					t.Errorf("found unexpectedly, got %v", val)
				}
			})
		}
	})
}

func BenchmarkGetPath(b *testing.B) {
	paths := []hl7.Path{
		hl7.MustCompilePath("MSH"),
		hl7.MustCompilePath("NTE(1)-3"),
	}

	for _, path := range paths {
		b.Run(path.String(), func(b *testing.B) {
			for b.Loop() {
				_, ok, err := hl7.GetPath(golden, path)
				if err != nil {
					b.Fatal(err)
				}
				if !ok {
					b.Fatal("not found")
				}
			}
		})
	}
}
