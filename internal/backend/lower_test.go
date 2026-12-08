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

func lowerGenerate(t *testing.T, src string) string {
	t.Helper()
	res, err := frontend.ParseSource(src)
	if err != nil {
		t.Fatalf("parse %q: %v", src, err)
	}
	subs := Lower(res)
	got, err := Generate(res, subs)
	if err != nil {
		t.Fatalf("generate %q: %v", src, err)
	}
	return got
}

func TestLowerUsingPlainType(t *testing.T) {
	got := lowerGenerate(t, "using handle = int;\n")
	if want := "typedef int handle ;"; !strings.Contains(got, want) {
		t.Errorf("got %q, want substring %q", got, want)
	}
}

func TestLowerUsingFunctionPointer(t *testing.T) {
	got := lowerGenerate(t, "using fn = void (*)(int a);\n")
	if want := "typedef void ( * fn ) ( int a ) ;"; !strings.Contains(got, want) {
		t.Errorf("got %q, want substring %q", got, want)
	}
}

func TestLowerUsingPointer(t *testing.T) {
	got := lowerGenerate(t, "using ip = int *;\n")
	if want := "typedef int *ip ;"; !strings.Contains(got, want) {
		t.Errorf("got %q, want substring %q", got, want)
	}
}

func TestLowerUsingArray(t *testing.T) {
	got := lowerGenerate(t, "using buf = int[10];\n")
	if want := "typedef int buf [ 10 ] ;"; !strings.Contains(got, want) {
		t.Errorf("got %q, want substring %q", got, want)
	}
}

func TestLowerUsingArray2D(t *testing.T) {
	got := lowerGenerate(t, "using grid = int[3][4];\n")
	if want := "typedef int grid [ 3 ] [ 4 ] ;"; !strings.Contains(got, want) {
		t.Errorf("got %q, want substring %q", got, want)
	}
}

func TestLowerUsingPointerArray(t *testing.T) {
	got := lowerGenerate(t, "using p = int*[5];\n")
	if want := "typedef int * p [ 5 ] ;"; !strings.Contains(got, want) {
		t.Errorf("got %q, want substring %q", got, want)
	}
}

func TestLowerBracedInitGainsAssign(t *testing.T) {
	got := lowerGenerate(t, "int c[]{0, 1};\n")
	if want := "int c[]= {0, 1};"; !strings.Contains(got, want) {
		t.Errorf("got %q, want substring %q", got, want)
	}
}

func TestLowerKeepsExistingAssign(t *testing.T) {
	got := lowerGenerate(t, "int a = 0;\n")
	if want := "int a = 0;"; !strings.Contains(got, want) {
		t.Errorf("got %q, want substring %q", got, want)
	}
	if strings.Contains(got, "= = {") {
		t.Errorf("existing assignment was double-rewritten: %q", got)
	}
}

func TestLowerLineCommentToBlock(t *testing.T) {
	got := lowerGenerate(t, "// hi there\nint a = 0;\n")
	if want := "/* hi there*/"; !strings.Contains(got, want) {
		t.Errorf("got %q, want substring %q", got, want)
	}
	if strings.Contains(got, "//") {
		t.Errorf("line comment not lowered: %q", got)
	}
}

func TestLowerCommentEscapesBlockClose(t *testing.T) {
	got := lowerGenerate(t, "// ends */ here\nint a = 0;\n")
	if strings.Contains(got, "*) here*/") {
		t.Errorf("unescaped block close leaked: %q", got)
	}
	if want := "/* ends * / here*/"; !strings.Contains(got, want) {
		t.Errorf("got %q, want substring %q", got, want)
	}
}

func TestLowerSkipsRegionBody(t *testing.T) {
	src := "#pragma c_scope_begin\n#include <stdio.h>\n#pragma c_scope_end\nusing handle = int;\n"
	got := lowerGenerate(t, src)
	if want := "typedef int handle ;"; !strings.Contains(got, want) {
		t.Errorf("alias outside region not lowered: %q", got)
	}
}
