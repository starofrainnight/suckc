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

// binding is a declared name in some scope. For array declarations Type
// holds the ELEMENT type and IsArray marks the shape (spec section 5).
// IsConst marks a const object, which the C89 3.4 constant gate needs.
type binding struct {
	Type    Type
	IsArray bool
	IsConst bool
}

// scope is a stack of frames; lookup searches innermost-first.
type scope struct {
	frames []map[string]binding
}

func (s *scope) push() {
	s.frames = append(s.frames, map[string]binding{})
}

func (s *scope) pop() {
	if len(s.frames) > 0 {
		s.frames = s.frames[:len(s.frames)-1]
	}
}

func (s *scope) declare(name string, b binding) {
	if len(s.frames) == 0 {
		s.push()
	}
	s.frames[len(s.frames)-1][name] = b
}

func (s *scope) lookup(name string) (binding, bool) {
	for i := len(s.frames) - 1; i >= 0; i-- {
		if b, ok := s.frames[i][name]; ok {
			return b, true
		}
	}
	return binding{}, false
}
