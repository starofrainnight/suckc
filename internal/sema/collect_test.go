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
	"testing"

	"github.com/starofrainnight/suckc/internal/frontend"
)

func TestPass1CollectsFunctionsAndFileVars(t *testing.T) {
	src := `int g = 1;
int arr[4] = {1,2,3,4};
int add(int a, int b);
int add(int a, int b) { return a + b; }
void nothing(void) { int local = 3; }
`
	res, err := frontend.ParseSource(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	a := &Analyzer{Opts: Options{TargetBits: 32, FileName: "t.suckc"}}
	if err := pass1(res, a); err != nil {
		t.Fatalf("pass1: %v", err)
	}
	if got, ok := a.Funcs["add"]; !ok || got != (Type{"int", 0}) {
		t.Errorf("Funcs[add] = %+v, %v; want int", got, ok)
	}
	if got, ok := a.Funcs["nothing"]; !ok || got != (Type{"void", 0}) {
		t.Errorf("Funcs[nothing] = %+v, %v; want void", got, ok)
	}
	if got, ok := a.FileVars["g"]; !ok || got.Type != (Type{"int", 0}) || got.IsArray {
		t.Errorf("FileVars[g] = %+v, %v", got, ok)
	}
	if got, ok := a.FileVars["arr"]; !ok || !got.IsArray || got.Type != (Type{"int", 0}) {
		t.Errorf("FileVars[arr] = %+v, %v; want element int, IsArray", got, ok)
	}
	if _, ok := a.FileVars["local"]; ok {
		t.Error("block-scope local must not be a file var")
	}
}

func TestPass1FunctionPointerReturnNotCollected(t *testing.T) {
	src := `int (*fp)(void);
`
	res, err := frontend.ParseSource(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	a := &Analyzer{Opts: Options{TargetBits: 32, FileName: "t.suckc"}}
	if err := pass1(res, a); err != nil {
		t.Fatalf("pass1: %v", err)
	}
	if _, ok := a.Funcs["fp"]; ok {
		t.Error("function-pointer variable must not enter Funcs")
	}
}
