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

// Package ast is the normalized, declaration-level representation of a SuckC
// translation unit. It is the Phase 2 foundation: the parse tree is a full
// C/C++ grammar tree with no notion of "what this declaration is"; this
// package classifies the top-level declarations so later passes (pure-C
// rewriting, grammar trimming, production header) can transform against a
// stable shape instead of re-inspecting grammar contexts.
//
// Granularity is the declaration, not the expression. Each node carries the
// token span [StartTok, StopTok] it was built from (indexes into
// ParseResult.Tokens), so a transform can re-emit the original text and
// replace only the parts it changes, with nothing lost. A full statement
// and expression AST is a later step; this skeleton answers "what kind of
// declaration is at the top level" first.
package ast

import "github.com/starofrainnight/suckc/internal/frontend"

// Node is any AST node.
type Node interface {
	// Span returns the inclusive token-index range the node covers.
	Span() (start, stop int)
}

// TranslationUnit is the root: the top-level declarations of one source file.
type TranslationUnit struct {
	Decls []Decl
}

// Decl is a top-level declaration.
type Decl interface {
	Node
	decl()
}

// DeclKind names the classification of a declaration, useful for tests and
// for passes that dispatch on kind.
type DeclKind int

const (
	// KindFunc is a function definition or prototype.
	KindFunc DeclKind = iota
	// KindVar is a variable declaration (simple declaration with a declarator).
	KindVar
	// KindTypedef is a typedef, using-declaration, or alias-declaration.
	KindTypedef
	// KindRegion is a C-scope region: imported vendor code, opaque here.
	KindRegion
	// KindLinkage is an `extern "C" { ... }` spec: its body is kept as
	// member declarations.
	KindLinkage
	// KindRaw is anything else kept verbatim (asm, static_assert, empty
	// declarations).
	KindRaw
)

func (k DeclKind) String() string {
	switch k {
	case KindFunc:
		return "func"
	case KindVar:
		return "var"
	case KindTypedef:
		return "typedef"
	case KindRegion:
		return "region"
	case KindLinkage:
		return "linkage"
	case KindRaw:
		return "raw"
	}
	return "unknown"
}

// span is embedded in every node to satisfy Node.
type span struct {
	StartTok int
	StopTok  int
}

func (s span) Span() (int, int) { return s.StartTok, s.StopTok }

// FuncDecl is a function declaration or definition. IsDefinition reports
// whether a body follows the signature (definition) or not (prototype).
// BodyStart is the token index of the body's opening `{` for a definition,
// or -1 for a prototype; a header can render the signature as span
// [StartTok, BodyStart-1].
type FuncDecl struct {
	span
	Name         string
	IsDefinition bool
	BodyStart    int
}

func (FuncDecl) decl() {}

// VarDecl is a variable declaration. Name is the declarator name when one
// could be extracted; empty otherwise (e.g. an abstract declarator).
// HasInitializer reports whether the declarator carries an initializer;
// InitStart is the token index of the `=` (or braced init) for an initialized
// declarator, or -1 otherwise.
type VarDecl struct {
	span
	Name           string
	HasInitializer bool
	InitStart      int
}

func (VarDecl) decl() {}

// TypedefDecl is a typedef/using/alias declaration. Name is the introduced
// name when one could be extracted.
type TypedefDecl struct {
	span
	Name string
}

func (TypedefDecl) decl() {}

// RegionDecl is a C-scope region. The body is imported vendor code and stays
// opaque; the span is between the two pragma markers.
type RegionDecl struct {
	span
}

func (RegionDecl) decl() {}

// LinkageDecl is an `extern "C" { ... }` specification. The span covers the
// whole construct; Members are its body declarations (the wrapper itself is
// erased when emitting C).
type LinkageDecl struct {
	span
	Members []Decl
}

func (LinkageDecl) decl() {}

// RawDecl is a declaration kept verbatim, with no finer classification.
type RawDecl struct {
	span
	Kind string // a short human label: "linkage", "asm", "static_assert", "empty"
}

func (RawDecl) decl() {}

// Render re-emits the source text of a node from its token span, using the
// original token text (substitutions are not applied here; this is the AST
// faithfulness check, not the code generator). It is used to prove the AST
// spans cover the input without loss.
func Render(res *frontend.ParseResult, n Node) string {
	start, stop := n.Span()
	if start < 0 {
		start = 0
	}
	if stop >= len(res.Tokens) {
		stop = len(res.Tokens) - 1
	}
	var b []byte
	for i := start; i <= stop; i++ {
		b = append(b, res.Tokens[i].GetText()...)
	}
	return string(b)
}
