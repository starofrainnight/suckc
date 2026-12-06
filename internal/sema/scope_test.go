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

func TestScopeShadowing(t *testing.T) {
	s := &scope{}
	s.push()
	s.declare("x", binding{Type: Type{"int", 0}, IsArray: false})
	s.push()
	s.declare("x", binding{Type: Type{"long", 0}, IsArray: false})
	b, ok := s.lookup("x")
	if !ok || b.Type != (Type{"long", 0}) {
		t.Fatalf("inner lookup = %+v, %v", b, ok)
	}
	s.pop()
	b, ok = s.lookup("x")
	if !ok || b.Type != (Type{"int", 0}) {
		t.Fatalf("outer lookup = %+v, %v", b, ok)
	}
	s.pop()
	if _, ok := s.lookup("x"); ok {
		t.Fatal("expected miss after popping all frames")
	}
}

func TestScopeUnknownName(t *testing.T) {
	s := &scope{}
	if _, ok := s.lookup("nope"); ok {
		t.Fatal("expected miss on empty scope")
	}
}
