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

	"github.com/antlr4-go/antlr/v4"

	"github.com/starofrainnight/suckc/internal/frontend"
	"github.com/starofrainnight/suckc/internal/parser"
)

// rejectTypedefs rejects every `typedef` written in SuckC code: SuckC uses
// `using name = type;` for aliases. A `typedef` inside a C-scope region is
// vendor C and is not parsed as a TypedefDeclaration, so it never reaches
// here; an InRegion guard stays as a belt-and-suspenders skip.
func rejectTypedefs(res *frontend.ParseResult, fileName string) error {
	var found error
	var walk func(t antlr.Tree)
	walk = func(t antlr.Tree) {
		if found != nil {
			return
		}
		if ctx, ok := t.(*parser.TypedefDeclarationContext); ok {
			idx := ctx.GetStart().GetTokenIndex()
			if !res.InRegion(idx) {
				found = typedefDiagnostic(res, ctx, fileName)
				return
			}
		}
		for i := 0; i < t.GetChildCount(); i++ {
			walk(t.GetChild(i))
		}
	}
	walk(res.Tree)
	return found
}

// typedefDiagnostic builds the file:line:col diagnostic for one typedef,
// carrying a concrete `using` rewrite where the shape allows one.
func typedefDiagnostic(res *frontend.ParseResult, ctx *parser.TypedefDeclarationContext, fileName string) error {
	idx := ctx.GetStart().GetTokenIndex()
	file, line := res.SourceAt(idx)
	if file == "" {
		file = fileName
	}
	msg := "typedef is not SuckC syntax; use 'using' instead"
	if suggestion := usingSuggestion(res, ctx); suggestion != "" {
		msg += " (e.g. '" + suggestion + "')"
	}
	return &Diagnostic{File: file, Line: line, Col: ctx.GetStart().GetColumn() + 1, Msg: msg}
}

// usingSuggestion rewrites the typedef as a `using` alias for the message, or
// returns "" when the shape is not one of the two the grammar produces.
func usingSuggestion(res *frontend.ParseResult, ctx *parser.TypedefDeclarationContext) string {
	if fp, ok := ctx.FunctionPointerDeclarator().(*parser.FunctionPointerDeclaratorContext); ok {
		name := terminalText(fp.TypedefName().Identifier())
		typ := spanText(res, fp.GetStart().GetTokenIndex(), fp.TypeSpecifier().GetStop().GetTokenIndex())
		params := spanText(res, fp.ParametersAndQualifiers().GetStart().GetTokenIndex(), fp.ParametersAndQualifiers().GetStop().GetTokenIndex())
		if name == "" || typ == "" {
			return ""
		}
		return "using " + name + " = " + typ + " (*)" + params
	}
	if sd, ok := ctx.SimpleTypedefDeclarator().(*parser.SimpleTypedefDeclaratorContext); ok {
		name := terminalText(sd.TypedefName().Identifier())
		var specs []string
		for _, ts := range sd.AllTypeSpecifier() {
			if s := spanText(res, ts.GetStart().GetTokenIndex(), ts.GetStop().GetTokenIndex()); s != "" {
				specs = append(specs, s)
			}
		}
		if name == "" || len(specs) == 0 {
			return ""
		}
		return "using " + name + " = " + strings.Join(specs, " ")
	}
	return ""
}

// spanText renders tokens [start, stop] with single spaces, skipping empty
// pieces. Out-of-range indexes are clamped.
func spanText(res *frontend.ParseResult, start, stop int) string {
	var parts []string
	for i := start; i <= stop; i++ {
		if i < 0 || i >= len(res.Tokens) {
			continue
		}
		if s := strings.TrimSpace(res.Tokens[i].GetText()); s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, " ")
}

// terminalText returns the text of a terminal node, or "" for nil.
func terminalText(t antlr.TerminalNode) string {
	if t == nil {
		return ""
	}
	return t.GetText()
}
