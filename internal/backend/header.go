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
	"errors"
	"strings"

	"github.com/antlr4-go/antlr/v4"

	"github.com/starofrainnight/suckc/internal/frontend"
	"github.com/starofrainnight/suckc/internal/parser"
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
	if res == nil || res.Tree == nil {
		return "", errors.New("backend: no parse tree")
	}

	repl := make(map[int]string, len(subs)+2*len(res.Regions)+len(res.LinkageSpecToks))
	for idx, text := range subs {
		repl[idx] = text
	}
	for _, idx := range res.ToErase() {
		repl[idx] = ""
	}

	h := &headerEmitter{tokens: res.Tokens, subs: repl}

	guard := sanitizeGuard(guardStem)
	var sb strings.Builder
	if guard != "" {
		sb.WriteString("#ifndef ")
		sb.WriteString(guard)
		sb.WriteString("\n#define ")
		sb.WriteString(guard)
		sb.WriteString("\n\n")
	}

	if seq := res.Tree.DeclarationSeq(); seq != nil {
		for _, decl := range seq.(*parser.DeclarationSeqContext).AllDeclaration() {
			line := h.declaration(decl.(*parser.DeclarationContext))
			if line == "" {
				continue
			}
			sb.WriteString(line)
			sb.WriteString("\n")
		}
	}

	if guard != "" {
		sb.WriteString("\n#endif /* ")
		sb.WriteString(guard)
		sb.WriteString(" */\n")
	}

	return sb.String(), nil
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

// declaration renders one top-level declaration as a header line (without the
// trailing newline). It returns "" when the declaration contributes nothing to
// the interface.
func (h *headerEmitter) declaration(ctx *parser.DeclarationContext) string {
	switch {
	case ctx.FunctionDefinition() != nil:
		fd := ctx.FunctionDefinition().(*parser.FunctionDefinitionContext)
		// Everything before the body, then a terminating semicolon.
		body := fd.FunctionBody()
		if body == nil {
			return ""
		}
		head := h.span(ctx.GetStart().GetTokenIndex(), body.GetStart().GetTokenIndex()-1)
		if head == "" {
			return ""
		}
		return head + " ;"
	case ctx.BlockDeclaration() != nil:
		return h.blockDeclaration(ctx.BlockDeclaration().(*parser.BlockDeclarationContext))
	case ctx.LinkageSpecification() != nil:
		// `extern "C" { ... }`: re-emit the members; the wrapper itself is
		// erased by ToErase, so its declarations stand on their own.
		ls := ctx.LinkageSpecification().(*parser.LinkageSpecificationContext)
		var lines []string
		if seq := ls.DeclarationSeq(); seq != nil {
			for _, d := range seq.(*parser.DeclarationSeqContext).AllDeclaration() {
				if l := h.declaration(d.(*parser.DeclarationContext)); l != "" {
					lines = append(lines, l)
				}
			}
		} else if d := ls.Declaration(); d != nil {
			if l := h.declaration(d.(*parser.DeclarationContext)); l != "" {
				lines = append(lines, l)
			}
		}
		return strings.Join(lines, "\n")
	case ctx.CImportRegion() != nil:
		// Imported vendor code; the consumer includes the vendor header.
		return ""
	case ctx.EmptyDeclaration_() != nil:
		return ""
	}
	return ""
}

// blockDeclaration renders a declaration that is not a function definition:
// typedef, using/alias, static_assert, asm, or a simple declaration (which
// loses any initializer and becomes an `extern` declaration, since a header
// declares storage, it does not define it).
func (h *headerEmitter) blockDeclaration(ctx *parser.BlockDeclarationContext) string {
	if sd := ctx.SimpleDeclaration(); sd != nil {
		simple := sd.(*parser.SimpleDeclarationContext)
		// With an initializer, emit the declaration without it and without a
		// defining storage class: `int c[]{0,1};` -> `extern int c [ ] ;`.
		// That is a valid declaration for an array of unknown bound and a
		// global variable alike; a bare `int a;` in a header would be a
		// tentative definition every including unit defines.
		if init := simple.InitDeclarator(); init != nil {
			id := init.(*parser.InitDeclaratorContext)
			if id.Initializer() != nil {
				nameEnd := id.Initializer().GetStart().GetTokenIndex() - 1
				head := h.span(ctx.GetStart().GetTokenIndex(), nameEnd)
				if head == "" {
					return ""
				}
				if !strings.HasPrefix(head, "extern ") && !strings.HasPrefix(head, "static ") {
					head = "extern " + head
				}
				return head + " ;"
			}
		}
		end := ctx.GetStop().GetTokenIndex()
		if semi := simple.Semi(); semi != nil {
			end = semi.GetSymbol().GetTokenIndex()
		}
		return h.span(ctx.GetStart().GetTokenIndex(), end)
	}
	// typedef, using, alias, static_assert, asm: keep verbatim.
	return h.span(ctx.GetStart().GetTokenIndex(), ctx.GetStop().GetTokenIndex())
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
