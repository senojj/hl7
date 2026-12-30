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

func BenchmarkParse(b *testing.B) {
	for b.Loop() {
		_, err := hl7.Parse(golden)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMessageReset(b *testing.B) {
	m, err := hl7.Parse(golden)
	if err != nil {
		b.Fatal(err)
	}

	for b.Loop() {
		err := m.Reset(golden)
		if err != nil {
			b.Fatal(err)
		}
	}
}
