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
	"errors"

	"github.com/antlr4-go/antlr/v4"

	"github.com/starofrainnight/suckc/internal/frontend"
	"github.com/starofrainnight/suckc/internal/parser"
)

// Build classifies the top-level declarations of a parsed translation unit
// into a TranslationUnit AST. It never fails on a well-formed parse tree: an
// unrecognized declaration becomes a RawDecl, not an error. A nil result or
// tree is the only error.
func Build(res *frontend.ParseResult) (*TranslationUnit, error) {
	if res == nil || res.Tree == nil {
		return nil, errors.New("ast: no parse tree")
	}

	tu := &TranslationUnit{}
	seq := res.Tree.DeclarationSeq()
	if seq == nil {
		return tu, nil
	}
	for _, d := range seq.(*parser.DeclarationSeqContext).AllDeclaration() {
		tu.Decls = append(tu.Decls, buildDecl(d.(*parser.DeclarationContext)))
	}
	return tu, nil
}

// buildDecl classifies one top-level declaration.
func buildDecl(ctx *parser.DeclarationContext) Decl {
	sp := span{ctx.GetStart().GetTokenIndex(), ctx.GetStop().GetTokenIndex()}

	switch {
	case ctx.FunctionDefinition() != nil:
		fd := ctx.FunctionDefinition().(*parser.FunctionDefinitionContext)
		return FuncDecl{
			span:         sp,
			Name:         declaratorName(fd),
			IsDefinition: fd.FunctionBody() != nil,
			BodyStart:    bodyStart(fd),
		}
	case ctx.BlockDeclaration() != nil:
		return buildBlockDecl(ctx.BlockDeclaration().(*parser.BlockDeclarationContext), sp)
	case ctx.CImportRegion() != nil:
		return RegionDecl{span: sp}
	case ctx.LinkageSpecification() != nil:
		return buildLinkage(ctx.LinkageSpecification().(*parser.LinkageSpecificationContext), sp)
	case ctx.EmptyDeclaration_() != nil:
		return RawDecl{span: sp, Kind: "empty"}
	}
	return RawDecl{span: sp, Kind: "unknown"}
}

// buildLinkage builds a LinkageDecl, classifying the members of the
// `extern "C" { ... }` body (or the single declaration after `extern "C"`).
func buildLinkage(ctx *parser.LinkageSpecificationContext, sp span) Decl {
	ld := LinkageDecl{span: sp}
	if seq := ctx.DeclarationSeq(); seq != nil {
		for _, d := range seq.(*parser.DeclarationSeqContext).AllDeclaration() {
			ld.Members = append(ld.Members, buildDecl(d.(*parser.DeclarationContext)))
		}
	} else if d := ctx.Declaration(); d != nil {
		ld.Members = append(ld.Members, buildDecl(d.(*parser.DeclarationContext)))
	}
	return ld
}

// buildBlockDecl classifies a blockDeclaration: typedef/using/alias as a
// TypedefDecl, a simple declaration with a declarator as a VarDecl, anything
// else (asm, static_assert) as a RawDecl.
func buildBlockDecl(ctx *parser.BlockDeclarationContext, sp span) Decl {
	switch {
	case ctx.TypedefDeclaration() != nil:
		return TypedefDecl{span: sp, Name: typedefName(ctx.TypedefDeclaration())}
	case ctx.AliasDeclaration() != nil:
		return TypedefDecl{span: sp, Name: aliasName(ctx.AliasDeclaration().(*parser.AliasDeclarationContext))}
	case ctx.UsingDeclaration() != nil, ctx.UsingDirective() != nil:
		return TypedefDecl{span: sp}
	case ctx.SimpleDeclaration() != nil:
		sd := ctx.SimpleDeclaration().(*parser.SimpleDeclarationContext)
		if sd.InitDeclarator() == nil {
			return RawDecl{span: sp, Kind: "empty"}
		}
		id := sd.InitDeclarator().(*parser.InitDeclaratorContext)
		return VarDecl{
			span:           sp,
			Name:           simpleDeclName(sd),
			HasInitializer: id.Initializer() != nil,
			InitStart:      initStart(id),
		}
	case ctx.AsmDefinition() != nil:
		return RawDecl{span: sp, Kind: "asm"}
	case ctx.StaticAssertDeclaration() != nil:
		return RawDecl{span: sp, Kind: "static_assert"}
	}
	return RawDecl{span: sp, Kind: "block"}
}

// declaratorName returns the name bound by a function definition's
// declarator, or "" if it cannot be extracted.
func declaratorName(fd parser.IFunctionDefinitionContext) string {
	return firstDeclaratorName(fd)
}

// bodyStart returns the token index of a function definition's body opening
// brace, or -1 for a prototype (no body).
func bodyStart(fd *parser.FunctionDefinitionContext) int {
	body := fd.FunctionBody()
	if body == nil {
		return -1
	}
	return body.GetStart().GetTokenIndex()
}

// initStart returns the token index at which an init-declarator's initializer
// begins, or -1 when there is no initializer.
func initStart(id *parser.InitDeclaratorContext) int {
	init := id.Initializer()
	if init == nil {
		return -1
	}
	return init.GetStart().GetTokenIndex()
}

// typedefName returns the name introduced by a typedef declaration.
func typedefName(td parser.ITypedefDeclarationContext) string {
	ctx := td.(*parser.TypedefDeclarationContext)
	if fp := ctx.FunctionPointerDeclarator(); fp != nil {
		return terminalText(fp.(*parser.FunctionPointerDeclaratorContext).TypedefName().Identifier())
	}
	if st := ctx.SimpleTypedefDeclarator(); st != nil {
		return terminalText(st.(*parser.SimpleTypedefDeclaratorContext).TypedefName().Identifier())
	}
	return ""
}

// aliasName returns the name introduced by `using X = Y;`.
func aliasName(a *parser.AliasDeclarationContext) string {
	return terminalText(a.Identifier())
}

// simpleDeclName returns the declarator name of a simple declaration.
func simpleDeclName(sd *parser.SimpleDeclarationContext) string {
	if sd.InitDeclarator() == nil {
		return ""
	}
	return firstDeclaratorName(sd.InitDeclarator().(*parser.InitDeclaratorContext))
}

// firstDeclaratorName walks a subtree depth-first and returns the first
// Identifier found inside a declaratorid, which is the declared name.
func firstDeclaratorName(root antlr.Tree) string {
	var name string
	var walk func(n antlr.Tree) bool
	walk = func(n antlr.Tree) bool {
		if ctx, ok := n.(*parser.DeclaratoridContext); ok {
			if id := firstIdentifierToken(ctx); id != nil {
				name = id.GetText()
				return true
			}
		}
		for i := 0; i < n.GetChildCount(); i++ {
			if walk(n.GetChild(i)) {
				return true
			}
		}
		return false
	}
	walk(root)
	return name
}

// firstIdentifierToken returns the first Identifier terminal below n, or nil.
func firstIdentifierToken(n antlr.Tree) antlr.TerminalNode {
	for i := 0; i < n.GetChildCount(); i++ {
		child := n.GetChild(i)
		if term, ok := child.(antlr.TerminalNode); ok {
			if term.GetSymbol().GetTokenType() == parser.SuckCParserIdentifier {
				return term
			}
			continue
		}
		if id := firstIdentifierToken(child); id != nil {
			return id
		}
	}
	return nil
}

// terminalText returns the text of a terminal node, or "" for nil.
func terminalText(n antlr.TerminalNode) string {
	if n == nil {
		return ""
	}
	return n.GetText()
}
