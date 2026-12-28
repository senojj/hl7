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

func BenchmarkParse_Found(b *testing.B) {
	cases := []struct {
		message []byte
		query   string
	}{
		{
			message: golden,
			query:   "OBR",
		},
		{
			message: golden,
			query:   "OBR-1",
		},
		{
			message: golden,
			query:   "OBR(0)-1(0)-1-1",
		},
		{
			message: golden,
			query:   "OBR-2",
		},
		{
			message: golden,
			query:   "OBR-3",
		},
		{
			message: golden,
			query:   "OBR-4",
		},
		{
			message: golden,
			query:   "OBR-4-1",
		},
		{
			message: golden,
			query:   "OBR-4-2",
		},
		{
			message: golden,
			query:   "OBR-4-3",
		},
		{
			message: golden,
			query:   "OBR-5",
		},
		{
			message: golden,
			query:   "OBR-6",
		},
		{
			message: golden,
			query:   "OBR-7",
		},
		{
			message: golden,
			query:   "OBX(1)",
		},
		{
			message: golden,
			query:   "OBX-2",
		},
		{
			message: golden,
			query:   "OBX(1)-2",
		},
		{
			message: golden,
			query:   "PID-3(1)",
		},
		{
			message: golden,
			query:   "PID-3(1)-4",
		},
		{
			message: golden,
			query:   "PID-5-6",
		},
		{
			message: golden,
			query:   "PID-5-6-1",
		},
		{
			message: golden,
			query:   "PID-5-6-2",
		},
	}

	b.Run("QueryLocation", func(b *testing.B) {
		for _, tc := range cases {
			b.Run(tc.query, func(b *testing.B) {
				message, err := hl7.Parse(tc.message)
				if err != nil {
					b.Fatalf("unexpected error: %v", err)
				}

				loc, err := hl7.ParseLocation(tc.query)
				if err != nil {
					b.Fatalf("unexpected error: %v", err)
				}

				for b.Loop() {
					_, _ = message.QueryLocation(loc)
				}
			})
		}
	})

	b.Run("Query", func(b *testing.B) {
		for _, tc := range cases {
			b.Run(tc.query, func(b *testing.B) {
				message, err := hl7.Parse(tc.message)
				if err != nil {
					b.Fatalf("unexpected error: %v", err)
				}

				for b.Loop() {
					_, _ = message.Query(tc.query)
				}
			})
		}
	})
}
