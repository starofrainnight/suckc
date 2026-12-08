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

import (
	"strings"
	"testing"
)

func TestTypedefRejectedWithSuggestion(t *testing.T) {
	_, err := analyzeSrc(t, "typedef int handle;\n", Options{})
	if err == nil {
		t.Fatal("expected typedef to be rejected")
	}
	if _, ok := err.(*Diagnostic); !ok {
		t.Fatalf("expected *Diagnostic, got %T: %v", err, err)
	}
	if !strings.Contains(err.Error(), "use 'using' instead") {
		t.Errorf("diagnostic does not advise using: %v", err)
	}
	if !strings.Contains(err.Error(), "using handle = int") {
		t.Errorf("diagnostic does not suggest the rewrite: %v", err)
	}
	if !strings.Contains(err.Error(), "test.suckc:1:1") {
		t.Errorf("diagnostic lacks file:line:col: %v", err)
	}
}

func TestTypedefFunctionPointerSuggestion(t *testing.T) {
	_, err := analyzeSrc(t, "typedef void (*fn)(int a);\n", Options{})
	if err == nil {
		t.Fatal("expected typedef to be rejected")
	}
	if want := "using fn = void (*)( int a )"; !strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want substring %q", err, want)
	}
}

func TestTypedefMultiSpecifierSuggestion(t *testing.T) {
	_, err := analyzeSrc(t, "typedef unsigned long long u64;\n", Options{})
	if err == nil {
		t.Fatal("expected typedef to be rejected")
	}
	if want := "using u64 = unsigned long long"; !strings.Contains(err.Error(), want) {
		t.Errorf("got %v, want substring %q", err, want)
	}
}

func TestUsingAccepted(t *testing.T) {
	if _, err := analyzeSrc(t, "using handle = int;\n", Options{}); err != nil {
		t.Errorf("using should be accepted, got %v", err)
	}
}

func TestTypedefInRegionAllowed(t *testing.T) {
	src := "#pragma c_scope_begin\ntypedef int vendor_t;\n#pragma c_scope_end\n"
	if _, err := analyzeSrc(t, src, Options{}); err != nil {
		t.Errorf("typedef inside region should be allowed, got %v", err)
	}
}
