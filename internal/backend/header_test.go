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
	"strings"
	"testing"

	"github.com/starofrainnight/suckc/internal/frontend"
)

func headerFor(t *testing.T, src, stem string) string {
	t.Helper()
	res, err := frontend.ParseSource(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	got, err := GenerateHeader(res, nil, stem)
	if err != nil {
		t.Fatalf("generate header: %v", err)
	}
	return got
}

func TestGenerateHeaderGuard(t *testing.T) {
	got := headerFor(t, "int a;\n", "my-mod")
	if !strings.HasPrefix(got, "#ifndef MY_MOD\n#define MY_MOD\n") {
		t.Errorf("missing/incorrect opening guard:\n%s", got)
	}
	if !strings.HasSuffix(got, "#endif /* MY_MOD */\n") {
		t.Errorf("missing/incorrect closing guard:\n%s", got)
	}
}

func TestGenerateHeaderNoGuardOnEmptyStem(t *testing.T) {
	got := headerFor(t, "int a;\n", "")
	if strings.Contains(got, "#ifndef") || strings.Contains(got, "#endif") {
		t.Errorf("expected no guard with empty stem, got:\n%s", got)
	}
	if !strings.Contains(got, "int a ;") {
		t.Errorf("expected declaration still emitted, got:\n%s", got)
	}
}

func TestGenerateHeaderKeepsTypedef(t *testing.T) {
	got := headerFor(t, "typedef int kknd;\n", "t")
	if !strings.Contains(got, "typedef int kknd ;") {
		t.Errorf("typedef missing from header:\n%s", got)
	}
}

func TestGenerateHeaderFunctionDefinitionBecomesPrototype(t *testing.T) {
	src := "int add(int a, int b) { return a + b; }\n"
	got := headerFor(t, src, "t")
	if strings.Contains(got, "return") || strings.Contains(got, "{") {
		t.Errorf("function body leaked into header:\n%s", got)
	}
	if !strings.Contains(got, "int add ( int a , int b ) ;") {
		t.Errorf("expected prototype, got:\n%s", got)
	}
}

func TestGenerateHeaderStripsInitializer(t *testing.T) {
	src := "int counter = 42;\n"
	got := headerFor(t, src, "t")
	if strings.Contains(got, "=") || strings.Contains(got, "42") {
		t.Errorf("initializer leaked into header:\n%s", got)
	}
	if !strings.Contains(got, "extern int counter ;") {
		t.Errorf("expected extern declaration, got:\n%s", got)
	}
}

func TestGenerateHeaderIncompleteArrayBecomesExtern(t *testing.T) {
	src := "int c[]{0, 1};\n"
	got := headerFor(t, src, "t")
	if !strings.Contains(got, "extern int c [ ] ;") {
		t.Errorf("expected extern incomplete-array declaration, got:\n%s", got)
	}
}

func TestGenerateHeaderKeepsStaticStorage(t *testing.T) {
	src := "static int hidden = 7;\n"
	got := headerFor(t, src, "t")
	if !strings.Contains(got, "static int hidden ;") {
		t.Errorf("expected static kept, got:\n%s", got)
	}
	if strings.Contains(got, "extern static") {
		t.Errorf("static must not gain extern:\n%s", got)
	}
}

func TestGenerateHeaderSkipsCImportRegion(t *testing.T) {
	src := "#pragma c_scope_begin\n#include <vendor.h>\n#pragma c_scope_end\nint a;\n"
	got := headerFor(t, src, "t")
	if strings.Contains(got, "vendor.h") || strings.Contains(got, "c_scope") {
		t.Errorf("C-scope region leaked into header:\n%s", got)
	}
	if !strings.Contains(got, "int a ;") {
		t.Errorf("following declaration missing:\n%s", got)
	}
}

func TestGenerateHeaderAppliesSubs(t *testing.T) {
	src := "auto i = 12;\n"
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
	got, err := GenerateHeader(res, map[int]string{autoIdx: "int"}, "t")
	if err != nil {
		t.Fatalf("generate header: %v", err)
	}
	if !strings.Contains(got, "extern int i ;") {
		t.Errorf("expected auto expanded to extern declaration, got:\n%s", got)
	}
}

func TestGenerateHeaderNoTree(t *testing.T) {
	if _, err := GenerateHeader(nil, nil, "t"); err == nil {
		t.Fatal("expected error for nil result")
	}
}
