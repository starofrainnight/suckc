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

package ast

import (
	"testing"

	"github.com/starofrainnight/suckc/internal/frontend"
)

func buildSrc(t *testing.T, src string) *TranslationUnit {
	t.Helper()
	res, err := frontend.ParseSource(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	tu, err := Build(res)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	return tu
}

func TestBuildFunctionName(t *testing.T) {
	tu := buildSrc(t, "int add(int a, int b) { return a + b; }\n")
	if len(tu.Decls) != 1 {
		t.Fatalf("want 1 decl, got %d", len(tu.Decls))
	}
	fd, ok := tu.Decls[0].(FuncDecl)
	if !ok {
		t.Fatalf("want FuncDecl, got %T", tu.Decls[0])
	}
	if fd.Name != "add" {
		t.Errorf("name = %q, want add", fd.Name)
	}
}

func TestBuildVarName(t *testing.T) {
	tu := buildSrc(t, "int counter = 42;\n")
	vd, ok := tu.Decls[0].(VarDecl)
	if !ok {
		t.Fatalf("want VarDecl, got %T", tu.Decls[0])
	}
	if vd.Name != "counter" {
		t.Errorf("name = %q, want counter", vd.Name)
	}
}

func TestBuildTypedefName(t *testing.T) {
	tu := buildSrc(t, "typedef int kknd;\n")
	td, ok := tu.Decls[0].(TypedefDecl)
	if !ok {
		t.Fatalf("want TypedefDecl, got %T", tu.Decls[0])
	}
	if td.Name != "kknd" {
		t.Errorf("name = %q, want kknd", td.Name)
	}
}

func TestBuildAliasName(t *testing.T) {
	tu := buildSrc(t, "using file_handle = int;\n")
	td, ok := tu.Decls[0].(TypedefDecl)
	if !ok {
		t.Fatalf("want TypedefDecl, got %T", tu.Decls[0])
	}
	if td.Name != "file_handle" {
		t.Errorf("name = %q, want file_handle", td.Name)
	}
}

func TestBuildRegion(t *testing.T) {
	tu := buildSrc(t, "#pragma c_scope_begin\n#include <vendor.h>\n#pragma c_scope_end\n")
	if _, ok := tu.Decls[0].(RegionDecl); !ok {
		t.Fatalf("want RegionDecl, got %T", tu.Decls[0])
	}
}

func TestBuildEmptyDeclaration(t *testing.T) {
	tu := buildSrc(t, "int a;\n;\n")
	raw, ok := tu.Decls[1].(RawDecl)
	if !ok {
		t.Fatalf("want RawDecl for empty decl, got %T", tu.Decls[1])
	}
	if raw.Kind != "empty" {
		t.Errorf("kind = %q, want empty", raw.Kind)
	}
}

func TestBuildSample(t *testing.T) {
	res, err := frontend.ParseFile("../../testdata/samples/full/SuckC.suckc")
	if err != nil {
		t.Fatalf("parse sample: %v", err)
	}
	tu, err := Build(res)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if len(tu.Decls) == 0 {
		t.Fatal("expected declarations from sample")
	}
	// Every node must carry a sane span.
	for i, d := range tu.Decls {
		start, stop := d.Span()
		if start > stop {
			t.Errorf("decl %d (%T): start %d > stop %d", i, d, start, stop)
		}
	}
}

func TestBuildNoTree(t *testing.T) {
	if _, err := Build(nil); err == nil {
		t.Fatal("expected error for nil result")
	}
}

func TestBuildFuncIsDefinition(t *testing.T) {
	def := buildSrc(t, "int add(int a, int b) { return a + b; }\n")
	if fd, ok := def.Decls[0].(FuncDecl); !ok || !fd.IsDefinition {
		t.Errorf("definition: want IsDefinition=true, got %#v", def.Decls[0])
	}
	proto := buildSrc(t, "int add(int a, int b);\n")
	vd, ok := proto.Decls[0].(VarDecl)
	if !ok {
		t.Fatalf("prototype: want VarDecl (simple declaration), got %T", proto.Decls[0])
	}
	if vd.HasInitializer {
		t.Errorf("prototype: want HasInitializer=false")
	}
}

func TestBuildVarHasInitializer(t *testing.T) {
	withInit := buildSrc(t, "int counter = 42;\n")
	if vd, ok := withInit.Decls[0].(VarDecl); !ok || !vd.HasInitializer {
		t.Errorf("with init: want HasInitializer=true, got %#v", withInit.Decls[0])
	}
	noInit := buildSrc(t, "int counter;\n")
	if vd, ok := noInit.Decls[0].(VarDecl); !ok || vd.HasInitializer {
		t.Errorf("no init: want HasInitializer=false, got %#v", noInit.Decls[0])
	}
}
