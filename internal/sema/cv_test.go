// Copyright 2026 Hong-She Liang
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: Apache-2.0

package sema

import "testing"

func TestStripCV(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"const int", "int"},
		{"int", "int"},
		{"const volatile int", "int"},
		{"unsigned int", "unsigned int"},
	}
	for _, c := range cases {
		if got := stripCV(c.in); got != c.want {
			t.Errorf("stripCV(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestValueReadStripsCVAddressOfKeepsIt(t *testing.T) {
	src := "const int c = 5;\nvoid f() { auto j = c; auto p = &c; }\n"
	subs, err := analyzeSrc(t, src, Options{TargetBits: 32, FileName: "t.suckc"})
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	got := allAutoSubs(t, src, subs)
	want := []string{"int", "const int *"}
	if len(got) != len(want) {
		t.Fatalf("subs = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("subs[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestEnumConstantDeducesInt(t *testing.T) {
	src := "enum Color { RED, GREEN = 3 };\nvoid f() { auto x = RED; }\n"
	subs, err := analyzeSrc(t, src, Options{TargetBits: 32, FileName: "t.suckc"})
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	got := allAutoSubs(t, src, subs)
	if len(got) != 1 || got[0] != "int" {
		t.Errorf("subs = %v, want [int]", got)
	}
}
