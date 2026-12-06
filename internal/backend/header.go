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

	"github.com/antlr4-go/antlr/v4"

	"github.com/starofrainnight/suckc/internal/ast"
	"github.com/starofrainnight/suckc/internal/frontend"
)

// GenerateHeader emits the public interface of a parsed SuckC translation
// unit: an include guard plus the file-scope declarations that another
// translation unit needs to use this one. It is the second output of the
// same pipeline as Generate (see docs/architecture.md §1): the `.h` carries
// the declarations the `.c` defines, so the pair can be dropped into an
// existing C/C++ build.
//
// Phase-1 extraction is deliberately shallow. It keeps typedefs, struct and
// union definitions, function prototypes (a definition's signature with the
// body dropped) and extern/global variable declarations; it strips
// initializers from simple declarations, since a header must not define
// storage. C-scope regions are skipped: they import vendor code, which the
// consumer already gets from the vendor header, not from here.
//
// guardStem names the include guard (typically the output file's base name
// without extension). Each token is emitted in source order, joined by a
// single space, with the same substitutions as Generate — enough for a
// readable, compilable header, without tryng to preserve the original
// whitespace of a slice of the file.
func GenerateHeader(res *frontend.ParseResult, subs map[int]string, guardStem string) (string, error) {
	tu, err := ast.Build(res)
	if err != nil {
		return "", err
	}
	return GenerateHeaderFromAST(res, tu, subs, guardStem)
}

// headerEmitter renders a token range of the shared token stream, applying the
// same substitutions as the source emitter so `auto` expansion and region
// erasure carry into the header.
type headerEmitter struct {
	tokens []antlr.Token
	subs   map[int]string
}

// span renders tokens [start, stop] inclusive, joined by single spaces.
// Out-of-range indexes are clamped away.
func (h *headerEmitter) span(start, stop int) string {
	if start < 0 {
		start = 0
	}
	if stop >= len(h.tokens) {
		stop = len(h.tokens) - 1
	}
	var parts []string
	for i := start; i <= stop; i++ {
		text, ok := h.subs[i]
		if !ok {
			text = h.tokens[i].GetText()
		}
		text = strings.TrimSpace(text)
		if text == "" {
			continue
		}
		parts = append(parts, text)
	}
	return strings.Join(parts, " ")
}

// sanitizeGuard turns a file stem into a valid C macro identifier:
// non-alphanumeric bytes become underscores, and an identifier that would
// start with a digit gets a leading underscore. Empty input yields "" (no
// guard).
func sanitizeGuard(stem string) string {
	if stem == "" {
		return ""
	}
	var b strings.Builder
	for _, r := range stem {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	g := b.String()
	if g == "" {
		return ""
	}
	if c := g[0]; c >= '0' && c <= '9' {
		g = "_" + g
	}
	return strings.ToUpper(g)
}
