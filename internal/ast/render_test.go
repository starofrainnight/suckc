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
	"strings"
	"testing"

	"github.com/starofrainnight/suckc/internal/frontend"
)

// nonWhitespace strips spaces and newlines so a span re-render can be compared
// against the source regardless of layout.
func nonWhitespace(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// TestRenderRoundTrip proves every declaration node's span re-emits exactly the
// source tokens it came from, so an AST consumer can transform locally without
// losing the rest of the file.
func TestRenderRoundTrip(t *testing.T) {
	src := `typedef int handle;
struct point { int x; int y; };
int global_counter = 0;
int add(int a, int b) { return a + b; }
`
	res, err := frontend.ParseSource(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	tu, err := Build(res)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	var rendered strings.Builder
	prev := 0
	for _, d := range tu.Decls {
		start, stop := d.Span()
		if start < prev {
			t.Fatalf("decl spans not monotonic: %d < %d", start, prev)
		}
		prev = stop + 1
		rendered.WriteString(Render(res, d))
	}
	if got, want := nonWhitespace(rendered.String()), nonWhitespace(src); got != want {
		t.Errorf("re-render mismatch\n got: %s\nwant: %s", got, want)
	}
}
