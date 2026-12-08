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

	"github.com/starofrainnight/suckc/internal/frontend"
	"github.com/starofrainnight/suckc/internal/parser"
)

// Lower computes the token substitutions that turn the C++ spellings the
// frontend accepts into their C89 equivalents, so the emitted .c/.h is plain
// C. It is a purely syntactic pass over the tree; the result is merged into
// the substitution map Generate and GenerateHeader already apply.
//
// Lowered forms:
//
//   - `using X = T;`            -> `typedef T X;`
//   - `int c[]{...}`            -> `int c[] = {...}`
//   - `// comment`              -> `/* comment */`
//
// Code inside a C-scope region is left untouched: it is vendor code the
// consumer compiles as-is, not SuckC to be lowered.
func Lower(res *frontend.ParseResult) map[int]string {
	subs := map[int]string{}
	if res == nil || res.Tree == nil {
		return subs
	}

	l := &lowerer{tokens: res.Tokens, subs: subs, res: res}
	l.walk(res.Tree)
	l.lowerComments()
	return subs
}

type lowerer struct {
	tokens []antlr.Token
	subs   map[int]string
	res    *frontend.ParseResult
}

// walk visits every rule context, dispatching the alias and initializer
// rewrites. Comments are hidden-channel tokens absent from the parse tree, so
// they are not seen here; lowerComments scans the token stream for them.
func (l *lowerer) walk(t antlr.Tree) {
	switch ctx := t.(type) {
	case *parser.AliasDeclarationContext:
		l.lowerAlias(ctx)
	case *parser.InitializerContext:
		l.lowerInitializer(ctx)
	}
	for i := 0; i < t.GetChildCount(); i++ {
		l.walk(t.GetChild(i))
	}
}

// inRegion reports whether the token at idx belongs to a C-scope region.
func (l *lowerer) inRegion(idx int) bool {
	return l.res.InRegion(idx)
}

// lowerAlias rewrites `using X = T;` to `typedef T X;`. The whole declaration
// collapses into its first token because the operand reorder (X after T) is
// not expressible as per-token replacements.
func (l *lowerer) lowerAlias(ctx *parser.AliasDeclarationContext) {
	start := ctx.GetStart().GetTokenIndex()
	stop := ctx.GetStop().GetTokenIndex()
	if l.inRegion(start) {
		return
	}
	assign := ctx.Assign()
	semi := ctx.Semi()
	name := ctx.Identifier()
	if assign == nil || semi == nil || name == nil {
		return
	}
	typeStart := assign.GetSymbol().GetTokenIndex() + 1
	typeStop := semi.GetSymbol().GetTokenIndex() - 1
	if typeStop < typeStart {
		return
	}
	decl := l.declarator(typeStart, typeStop, name.GetText())
	if decl == "" {
		return
	}
	l.subs[start] = "typedef " + decl + " ;"
	for i := start + 1; i <= stop; i++ {
		l.subs[i] = ""
	}
}

// declarator renders the type-id tokens [start, stop] with the alias name
// placed where C declares it: as a plain type the name trails the type; in a
// pointer/array/function abstract declarator the name goes inside the
// declarator (`(*)(int)` -> `(*name)(int)`, `[10]` -> `name[10]`).
func (l *lowerer) declarator(start, stop int, name string) string {
	var toks []string
	for i := start; i <= stop; i++ {
		if i < 0 || i >= len(l.tokens) {
			continue
		}
		s := l.tokens[i].GetText()
		if v, ok := l.subs[i]; ok {
			s = v
		}
		s = strings.TrimSpace(s)
		if s != "" {
			toks = append(toks, s)
		}
	}
	if len(toks) == 0 {
		return ""
	}
	// `( * )` abstract pointer declarator: name goes before the closing `)`.
	for i := 0; i+2 < len(toks); i++ {
		if toks[i] == "(" && toks[i+1] == "*" && toks[i+2] == ")" {
			toks[i+2] = name + " )"
			return strings.Join(toks, " ")
		}
	}
	// Array declarator: name goes before `[`.
	for i, t := range toks {
		if t == "[" {
			return strings.Join(toks[:i], " ") + " " + name + " " + strings.Join(toks[i:], " ")
		}
	}
	// Pointer type ending in `*`: name goes after the `*`.
	if toks[len(toks)-1] == "*" {
		toks[len(toks)-1] = "*" + name
		return strings.Join(toks, " ")
	}
	return strings.Join(toks, " ") + " " + name
}

// lowerInitializer adds the `=` a C89 braced initializer requires:
// `int c[]{0,1}` -> `int c[] = {0,1}`. An initializer that already has `=` is
// left alone.
func (l *lowerer) lowerInitializer(ctx *parser.InitializerContext) {
	boe, ok := ctx.BraceOrEqualInitializer().(*parser.BraceOrEqualInitializerContext)
	if !ok {
		return
	}
	if boe.Assign() != nil {
		return
	}
	braced, ok := boe.BracedInitList().(*parser.BracedInitListContext)
	if !ok {
		return
	}
	lbrace := braced.LeftBrace()
	if lbrace == nil {
		return
	}
	idx := lbrace.GetSymbol().GetTokenIndex()
	if l.inRegion(idx) {
		return
	}
	l.subs[idx] = "= {"
}

// lowerComments rewrites each `// comment` into `/* comment */`. The line
// comment token carries no trailing newline, which stays a separate token.
func (l *lowerer) lowerComments() {
	for i, tok := range l.tokens {
		text := tok.GetText()
		if !strings.HasPrefix(text, "//") || l.inRegion(i) {
			continue
		}
		body := strings.ReplaceAll(strings.TrimPrefix(text, "//"), "*/", "* /")
		l.subs[i] = "/*" + body + "*/"
	}
}

// render joins the raw text of tokens [start, stop] with single spaces,
// trimming and skipping empty pieces.
func (l *lowerer) render(start, stop int) string {
	var parts []string
	for i := start; i <= stop; i++ {
		if i < 0 || i >= len(l.tokens) {
			continue
		}
		if s, ok := l.subs[i]; ok {
			if s = strings.TrimSpace(s); s != "" {
				parts = append(parts, s)
			}
			continue
		}
		if s := strings.TrimSpace(l.tokens[i].GetText()); s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, " ")
}
