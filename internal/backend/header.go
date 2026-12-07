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
	"crypto/sha1"
	"encoding/hex"
	"io"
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
// guardStem is retained for call-site compatibility; the include guard is now
// a UUID digest of the token stream (headerGuard), independent of the output
// name. Each token is emitted in source order, joined by a single space, with
// the same substitutions as Generate — enough for a readable, compilable
// header, without trying to preserve the original whitespace of a slice of
// the file.
func GenerateHeader(res *frontend.ParseResult, subs map[int]string, guardStem string) (string, error) {
	_ = guardStem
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

// guardPrefix starts every generated include guard. The suffix is a UUID
// derived from the translation unit's token stream, so the guard is unique
// per source and stable across regenerations.
const guardPrefix = "_9M_SUCKC_"

// headerGuard builds the include-guard macro for a parsed unit: guardPrefix
// followed by a UUID-shaped digest of the token stream, e.g.
// `_9M_SUCKC_49507ECD_01C5_0018_024A_187C5586D56E`. The digest is the source
// SHA-1 truncated to 16 bytes and rendered as eight uppercase hex groups
// (8-4-4-4-12) joined by underscores, a valid C identifier.
func headerGuard(res *frontend.ParseResult) string {
	h := sha1.New()
	for _, tok := range res.Tokens {
		io.WriteString(h, tok.GetText())
		io.WriteString(h, "\x00")
	}
	sum := h.Sum(nil)
	var u [16]byte
	copy(u[:], sum[:16])
	u[6] = (u[6] & 0x0f) | 0x50 // version 5 (name-based, SHA-1)
	u[8] = (u[8] & 0x3f) | 0x80 // RFC 4122 variant
	hexs := strings.ToUpper(hex.EncodeToString(u[:]))
	return guardPrefix + hexs[0:8] + "_" + hexs[8:12] + "_" +
		hexs[12:16] + "_" + hexs[16:20] + "_" + hexs[20:32]
}
