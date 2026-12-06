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

	"github.com/antlr4-go/antlr/v4"

	"github.com/starofrainnight/suckc/internal/ast"
	"github.com/starofrainnight/suckc/internal/frontend"
)

// visibleNonErased returns the set of token indexes that are on the default
// channel (real source, not hidden whitespace/comment/preprocessor tokens)
// and are not erased by the .c emitter. These are exactly the tokens the
// declaration AST is expected to account for.
func visibleNonErased(res *frontend.ParseResult, erase map[int]bool) map[int]bool {
	want := make(map[int]bool)
	for i, tok := range res.Tokens {
		if erase[i] || tok.GetTokenType() == antlr.TokenEOF {
			continue
		}
		if tok.GetChannel() != antlr.TokenDefaultChannel {
			continue
		}
		want[i] = true
	}
	return want
}

// TestASTCoversGenerate proves the declaration AST accounts for every real
// top-level token the .c emitter emits: each visible, non-erased token must
// fall inside some declaration's span. The .c emitter walks the tree on its
// own, so this guards against the AST silently drifting from what Generate
// actually emits.
func TestASTCoversGenerate(t *testing.T) {
	src := `typedef void (*func_type)(int a);
typedef int kknd;
struct point { int x; int y; };
int a = 0;
int c[] = {0, 1};
extern "C" {
    int vendor_call(int);
}
void func_a(void) { printf("func_a\n"); }
`
	res, err := frontend.ParseSource(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	tu, err := ast.Build(res)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if _, err := Generate(res, nil); err != nil {
		t.Fatalf("generate: %v", err)
	}
	assertCovered(t, res, tu)
}

// TestASTCoversGenerateSample runs the same coverage check on the tracked
// sample, which exercises C-scope regions and auto deduction.
func TestASTCoversGenerateSample(t *testing.T) {
	res, err := frontend.ParseFile("../../testdata/samples/full/SuckC.suckc")
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	tu, err := ast.Build(res)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if _, err := Generate(res, nil); err != nil {
		t.Fatalf("generate: %v", err)
	}
	assertCovered(t, res, tu)
}

// assertCovered checks that every visible, non-erased token falls inside some
// declaration's span.
func assertCovered(t *testing.T, res *frontend.ParseResult, tu *ast.TranslationUnit) {
	t.Helper()
	erase := make(map[int]bool)
	for _, idx := range res.ToErase() {
		erase[idx] = true
	}
	covered := make(map[int]bool)
	for _, d := range tu.Decls {
		start, stop := d.Span()
		for i := start; i <= stop; i++ {
			covered[i] = true
		}
	}
	for idx := range visibleNonErased(res, erase) {
		if !covered[idx] {
			t.Errorf("token %d %q is emitted by Generate but no declaration covers it",
				idx, res.Tokens[idx].GetText())
		}
	}
}

// TestASTSpansMonotonic pins that top-level declaration spans advance in
// source order and never overlap, so a pass can splice the file by span.
func TestASTSpansMonotonic(t *testing.T) {
	src := "int a = 0;\nint f(int x) { return x; }\nstruct s { int m; };\n"
	res, err := frontend.ParseSource(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	tu, err := ast.Build(res)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	prev := -1
	for i, d := range tu.Decls {
		start, stop := d.Span()
		if start <= prev {
			t.Errorf("decl %d (%T): start %d not after previous stop %d", i, d, start, prev)
		}
		if start > stop {
			t.Errorf("decl %d (%T): start %d > stop %d", i, d, start, stop)
		}
		prev = stop
	}
}
