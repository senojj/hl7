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

func TestQuery_Found(t *testing.T) {
	cases := []struct {
		message []byte
		query   string
		want    []byte
	}{
		{
			message: golden,
			query:   "OBR",
			want: []byte(
				"OBR|1|ORD1001|FIL2001|80053^COMPREHENSIVE METABOLIC PANEL^L" +
					"N|||20261222193000",
			),
		},
		{
			message: golden,
			query:   "OBR-1",
			want:    []byte("1"),
		},
		{
			message: golden,
			query:   "OBR-2",
			want:    []byte("ORD1001"),
		},
		{
			message: golden,
			query:   "OBR-3",
			want:    []byte("FIL2001"),
		},
		{
			message: golden,
			query:   "OBR-4",
			want:    []byte("80053^COMPREHENSIVE METABOLIC PANEL^LN"),
		},
		{
			message: golden,
			query:   "OBR-4-1",
			want:    []byte("80053"),
		},
		{
			message: golden,
			query:   "OBR-4-2",
			want:    []byte("COMPREHENSIVE METABOLIC PANEL"),
		},
		{
			message: golden,
			query:   "OBR-4-3",
			want:    []byte("LN"),
		},
		{
			message: golden,
			query:   "OBR-5",
			want:    []byte(""),
		},
		{
			message: golden,
			query:   "OBR-6",
			want:    []byte(""),
		},
		{
			message: golden,
			query:   "OBR-7",
			want:    []byte("20261222193000"),
		},
		{
			message: golden,
			query:   "OBR(0)-1(0)-1-1",
			want:    []byte("1"),
		},
		{
			message: golden,
			query:   "OBX(1)",
			want: []byte(
				"OBX|2|TX|8251-1^COMMENT^LN|1|Sample hemolyzed \\F\\ clotted" +
					"; range is 70\\S\\110 mg\\T\\dL \\R\\ repeat\\E\\retest" +
					" advised.||||||F",
			),
		},
		{
			message: golden,
			query:   "OBX-2",
			want:    []byte("CWE"),
		},
		{
			message: golden,
			query:   "OBX(1)-2",
			want:    []byte("TX"),
		},
		{
			message: golden,
			query:   "PID-3(1)",
			want:    []byte("987-65-4321^^^SSA^SS"),
		},
		{
			message: golden,
			query:   "PID-3(1)-4",
			want:    []byte("SSA"),
		},
		{
			message: golden,
			query:   "PID-5-6",
			want:    []byte("PHD&MD"),
		},
		{
			message: golden,
			query:   "PID-5-6-1",
			want:    []byte("PHD"),
		},
		{
			message: golden,
			query:   "PID-5-6-2",
			want:    []byte("MD"),
		},
	}

	for _, tc := range cases {
		t.Run(tc.query, func(t *testing.T) {
			got, err := hl7.Query(tc.message, tc.query)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !bytes.Equal(got, tc.want) {
				t.Errorf("expected %q, got %q", tc.want, got)
			}
		})
	}
}

func TestQuery_InvalidMessage(t *testing.T) {
	cases := []struct {
		name string
		message []byte
		query   string
	}{
		{
			name: "short message",
			message: []byte("M\r"),
			query:   "OBR",
		},
		{
			name: "missing MSH",
			message: []byte("OBR|1|HELLO|WORLD\r"),
			query:   "OBR-1",
		},
		{
			name: "missing termination",
			message: []byte("MSH|"),
			query:   "MSH",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := hl7.Query(tc.message, tc.query)
			if !errors.Is(err, hl7.ErrInvalidMessage) {
				t.Errorf("expected InvalidMessage error, got %v", err)
			}
		})
	}
}
func TestQuery_NotFound(t *testing.T) {
	cases := []struct {
		message []byte
		query   string
	}{
		{
			message: golden,
			query:   "FFF",
		},
		{
			message: golden,
			query:   "OBR(99)",
		},
		{
			message: golden,
			query:   "OBR-99",
		},
		{
			message: golden,
			query:   "OBR-1(99)",
		},
		{
			message: golden,
			query:   "OBR-1-99",
		},
		{
			message: golden,
			query:   "OBR-4-2-99",
		},
	}

	for _, tc := range cases {
		t.Run(tc.query, func(t *testing.T) {
			_, err := hl7.Query(tc.message, tc.query)
			if !errors.Is(err, hl7.ErrNotFound) {
				t.Errorf("expected NotFound error, got %v", err)
			}
		})
	}
}
