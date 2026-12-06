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

	guard := sanitizeGuard(guardStem)
	var sb strings.Builder
	if guard != "" {
		sb.WriteString("#ifndef ")
		sb.WriteString(guard)
		sb.WriteString("\n#define ")
		sb.WriteString(guard)
		sb.WriteString("\n\n")
	}

	for _, d := range tu.Decls {
		line := h.decl(d)
		if line == "" {
			continue
		}
		sb.WriteString(line)
		sb.WriteString("\n")
	}

	if guard != "" {
		sb.WriteString("\n#endif /* ")
		sb.WriteString(guard)
		sb.WriteString(" */\n")
	}

	return sb.String(), nil
}

// decl renders one AST declaration as a header line, or "" when it contributes
// nothing to the interface.
func (h *headerEmitter) decl(d ast.Decl) string {
	switch n := d.(type) {
	case ast.FuncDecl:
		if !n.IsDefinition || n.BodyStart < 0 {
			return ""
		}
		start, _ := n.Span()
		head := h.span(start, n.BodyStart-1)
		if head == "" {
			return ""
		}
		return head + " ;"
	case ast.VarDecl:
		start, stop := n.Span()
		if n.HasInitializer && n.InitStart >= 0 {
			head := h.span(start, n.InitStart-1)
			if head == "" {
				return ""
			}
			if !strings.HasPrefix(head, "extern ") && !strings.HasPrefix(head, "static ") {
				head = "extern " + head
			}
			return head + " ;"
		}
		return h.span(start, stop)
	case ast.TypedefDecl:
		start, stop := n.Span()
		return h.span(start, stop)
	case ast.LinkageDecl:
		var lines []string
		for _, m := range n.Members {
			if l := h.decl(m); l != "" {
				lines = append(lines, l)
			}
		}
		return strings.Join(lines, "\n")
	case ast.RegionDecl:
		return ""
	case ast.RawDecl:
		if n.Kind == "empty" {
			return ""
		}
		start, stop := n.Span()
		return h.span(start, stop)
	}
	return ""
}
