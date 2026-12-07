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
	if !strings.Contains(got, "#ifndef "+guardPrefix) {
		t.Errorf("missing UUID guard prefix:\n%s", got)
	}
	// Guard must be stable for identical source.
	again := headerFor(t, "int a;\n", "other-stem")
	if !strings.Contains(again, headerPrefixLine(got)) {
		t.Errorf("guard not stable across stems:\n%s\nvs\n%s", got, again)
	}
	if !strings.HasSuffix(got, " */\n") {
		t.Errorf("missing closing guard comment:\n%s", got)
	}
}

func headerPrefixLine(h string) string {
	for _, line := range strings.Split(h, "\n") {
		if strings.HasPrefix(line, "#ifndef ") {
			return line
		}
	}
	return ""
}

func TestGenerateHeaderExternCBlock(t *testing.T) {
	src := "typedef int kknd;\nint counter = 42;\nint add(int a, int b) { return a + b; }\n"
	got := headerFor(t, src, "t")
	if !strings.Contains(got, "#ifdef __cplusplus\nextern \"C\" {\n#endif") {
		t.Errorf("missing extern C opening:\n%s", got)
	}
	if !strings.Contains(got, "#ifdef __cplusplus\n}\n#endif") {
		t.Errorf("missing extern C closing:\n%s", got)
	}
	// Types sit outside the C block; variables and prototypes inside it.
	open := strings.Index(got, "extern \"C\" {")
	typedefIdx := strings.Index(got, "typedef int kknd ;")
	externIdx := strings.Index(got, "extern int counter ;")
	protoIdx := strings.Index(got, "int add ( int a , int b ) ;")
	if typedefIdx < 0 || typedefIdx > open {
		t.Errorf("typedef should precede the extern C block:\n%s", got)
	}
	if externIdx < open || protoIdx < open {
		t.Errorf("extern var and prototype should follow the C block open:\n%s", got)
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
	if strings.Contains(got, "return") {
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
