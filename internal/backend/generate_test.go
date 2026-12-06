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

package backend

import (
	"testing"

	"github.com/starofrainnight/suckc/internal/frontend"
)

func TestGenerateRoundTrip(t *testing.T) {
	src := "typedef void (*func_type)(int a);\ntypedef int kknd;\nint a = 0;\n\nvoid func_a() { printf(\"func_a\\n\"); }\n"
	res, err := frontend.ParseSource(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	got, err := Generate(res, nil)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if got != src {
		t.Errorf("expected output to equal input, got:\n%s", got)
	}
}

func TestGeneratePreservesCommentsAndWhitespace(t *testing.T) {
	src := "// leading comment\nint a = 0; // trailing\n\n/* block */\nvoid f() {}\n"
	res, err := frontend.ParseSource(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	got, err := Generate(res, nil)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if got != src {
		t.Errorf("expected output to equal input, got:\n%s", got)
	}
}

func TestGenerateEmptySource(t *testing.T) {
	res, err := frontend.ParseSource("")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	got, err := Generate(res, nil)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if got != "" {
		t.Errorf("expected empty output, got: %q", got)
	}
}

func TestGenerateNoTree(t *testing.T) {
	if _, err := Generate(nil, nil); err == nil {
		t.Fatal("expected error for nil result")
	}
}

func TestGenerateAppliesSubs(t *testing.T) {
	src := "int a = 0;\nauto i = 12;\n"
	res, err := frontend.ParseSource(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	var autoIdx int
	for _, tok := range res.Tokens {
		if tok.GetText() == "auto" {
			autoIdx = tok.GetTokenIndex()
		}
	}
	got, err := Generate(res, map[int]string{autoIdx: "int"})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	want := "int a = 0;\nint i = 12;\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
