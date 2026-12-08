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

// Package sema performs semantic analysis on a parsed SuckC translation
// unit: it deduces the concrete type of block-scope auto declarations and
// returns a token-index substitution map for the backend emitter.
package sema

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/starofrainnight/suckc/internal/frontend"
)

// Options configures semantic analysis.
type Options struct {
	TargetBits int    // 16, 32 or 64; 0 means host width
	FileName   string // source file name used in diagnostics
}

// resolved returns opts with TargetBits defaulted to the host width.
func (o Options) resolved() Options {
	if o.TargetBits == 0 {
		o.TargetBits = strconv.IntSize
	}
	return o
}

// Subs maps a token index to the replacement text for that token.
type Subs map[int]string

// Error is a deduction diagnostic in file:line:col form.
type Error struct {
	File string
	Line int
	Col  int // 1-based
	Msg  string
}

func (e *Error) Error() string {
	return fmt.Sprintf("%s:%d:%d: cannot deduce type for 'auto': %s",
		e.File, e.Line, e.Col, e.Msg)
}

// Diagnostic is a language-rule rejection (something SuckC does not accept,
// as opposed to an auto-deduction failure), in file:line:col form. Its Msg is
// the full human-readable message.
type Diagnostic struct {
	File string
	Line int
	Col  int // 1-based
	Msg  string
}

func (d *Diagnostic) Error() string {
	return fmt.Sprintf("%s:%d:%d: %s", d.File, d.Line, d.Col, d.Msg)
}

// Analyze deduces auto types in the parsed translation unit and returns the
// substitutions the backend must apply during emission.
func Analyze(res *frontend.ParseResult, opts Options) (Subs, error) {
	if res == nil || res.Tree == nil {
		return nil, errors.New("sema: no parse tree")
	}
	opts = opts.resolved()
	switch opts.TargetBits {
	case 16, 32, 64:
	default:
		return nil, fmt.Errorf("sema: invalid target bits %d (must be 16, 32, or 64)", opts.TargetBits)
	}
	a := newAnalyzer(opts)
	if err := pass1(res, a); err != nil {
		return nil, err
	}
	if err := pass1b(a); err != nil {
		return nil, err
	}
	if err := pass2(res, a); err != nil {
		return nil, err
	}
	if err := scanForbiddenAutos(res, a); err != nil {
		return nil, err
	}
	if err := checkCCalls(res, a); err != nil {
		return nil, err
	}
	if err := rejectTypedefs(res, opts.FileName); err != nil {
		return nil, err
	}
	return a.Subs, nil
}
