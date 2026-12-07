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

	"github.com/starofrainnight/suckc/internal/ast"
	"github.com/starofrainnight/suckc/internal/frontend"
)

// GenerateHeaderFromAST emits the public interface of a translation unit from
// its declaration AST. It produces the same bytes as GenerateHeader: the
// declaration classification and the initializer/body boundaries come from
// the AST nodes instead of re-inspecting grammar contexts, so the header no
// longer depends on the parser tree shape.
func GenerateHeaderFromAST(res *frontend.ParseResult, tu *ast.TranslationUnit, subs map[int]string, guardStem string) (string, error) {
	if res == nil || res.Tree == nil {
		return "", errors.New("backend: no parse tree")
	}
	if tu == nil {
		return "", errors.New("backend: no AST")
	}

	repl := make(map[int]string, len(subs)+2*len(res.Regions)+len(res.LinkageSpecToks))
	for idx, text := range subs {
		repl[idx] = text
	}
	for _, idx := range res.ToErase() {
		repl[idx] = ""
	}

	h := &headerEmitter{tokens: res.Tokens, subs: repl}

	guard := headerGuard(res)

	var types []string   // typedefs, structs, raw declarations — outside the C block
	var externs []string // variables and prototypes — inside extern "C"
	for _, d := range tu.Decls {
		typ, ext := h.classify(d)
		for _, l := range typ {
			types = append(types, l)
		}
		for _, l := range ext {
			externs = append(externs, l)
		}
	}

	var sb strings.Builder
	sb.WriteString("#ifndef ")
	sb.WriteString(guard)
	sb.WriteString("\n#define ")
	sb.WriteString(guard)
	sb.WriteString("\n\n")

	for _, l := range types {
		sb.WriteString(l)
		sb.WriteString("\n")
	}

	if len(externs) > 0 {
		sb.WriteString("\n")
		sb.WriteString("#ifdef __cplusplus\nextern \"C\" {\n#endif\n\n")
		for _, l := range externs {
			sb.WriteString(l)
			sb.WriteString("\n")
		}
		sb.WriteString("\n#ifdef __cplusplus\n}\n#endif\n")
	}

	sb.WriteString("\n#endif /* ")
	sb.WriteString(guard)
	sb.WriteString(" */\n")

	return sb.String(), nil
}

// classify splits one declaration into lines that belong outside the
// extern "C" block (types, structs) and lines that belong inside it
// (variables and function prototypes).
func (h *headerEmitter) classify(d ast.Decl) (types, externs []string) {
	switch n := d.(type) {
	case ast.FuncDecl:
		if !n.IsDefinition || n.BodyStart < 0 {
			return nil, nil
		}
		start, _ := n.Span()
		head := h.span(start, n.BodyStart-1)
		if head == "" {
			return nil, nil
		}
		return nil, []string{head + " ;"}
	case ast.VarDecl:
		start, stop := n.Span()
		if n.HasInitializer && n.InitStart >= 0 {
			head := h.span(start, n.InitStart-1)
			if head == "" {
				return nil, nil
			}
			if !strings.HasPrefix(head, "extern ") && !strings.HasPrefix(head, "static ") {
				head = "extern " + head
			}
			return nil, []string{head + " ;"}
		}
		return nil, []string{h.span(start, stop)}
	case ast.TypedefDecl:
		start, stop := n.Span()
		return []string{h.span(start, stop)}, nil
	case ast.LinkageDecl:
		for _, m := range n.Members {
			t, e := h.classify(m)
			types = append(types, t...)
			externs = append(externs, e...)
		}
		return types, externs
	case ast.RegionDecl:
		return nil, nil
	case ast.RawDecl:
		if n.Kind == "empty" {
			return nil, nil
		}
		start, stop := n.Span()
		return []string{h.span(start, stop)}, nil
	}
	return nil, nil
}
