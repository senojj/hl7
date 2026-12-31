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
	"fmt"
	"log"
	"testing"

	"github.com/senojj/hl7"
)

func ExampleMessage_GetPath() {
	data := "MSH|^~\\&|LAB_SYS|MAIN_HOSP|EHR_APP|CLINIC_A|20261222201000" +
		"||ORU^R01^ORU_R01|MSG00001|P|2.7\r" +
		"PID|1||123456^^^HOSP^MR~987-65-4321^^^SSA^SS||DOE^JOHN^A^JR" +
		"^DR^PHD&MD||19800515|M|||123 MAIN ST^APT 4B^TOLEDO^OH^43604" +
		"^USA^H||419-555-0100^PRN^PH~419-555-0199^WPN^CP\r" +
		"OBR|1|ORD1001|FIL2001|80053^COMPREHENSIVE METABOLIC PANEL^L" +
		"N|||20261222193000\r" +
		"OBX|1|CWE|1234-5^ORGANISM^LN|1|STAPH^Staphylococcus^LN~STRE" +
		"P^Streptococcus^LN||||||F\r" +
		"OBX|2|TX|8251-1^COMMENT^LN|1|Sample hemolyzed \\F\\ clotted" +
		"; range is 70\\S\\110 mg\\T\\dL \\R\\ repeat\\E\\retest adv" +
		"ised.||||||F\r" +
		"NTE|1|L|First note on result.\r" +
		"NTE|2|L|Second note\\S\\truncated text#\r"

	surname := hl7.MustCompilePath("PID-5-1")

	message, err := hl7.Parse([]byte(data))
	if err != nil {
		log.Fatal(err)
	}

	value, ok := message.GetPath(surname)
	if !ok {
		log.Fatal("not found")
	}

	fmt.Println(string(value)) // Output: DOE
}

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
