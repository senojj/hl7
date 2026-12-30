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
