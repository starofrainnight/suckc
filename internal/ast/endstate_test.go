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
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/starofrainnight/suckc/internal/frontend"
)

// TestEndStateCompilesC89 is the Phase 2 acceptance gate: a real C module's
// declarations survive the AST round-trip and the re-rendered source still
// compiles as C89. This ties the AST skeleton to the project's end state
// instead of to an internal notion of correctness.
func TestEndStateCompilesC89(t *testing.T) {
	if _, err := exec.LookPath("gcc"); err != nil {
		t.Skip("gcc not available")
	}
	src := `typedef int size_t_alias;

struct point {
    int x;
    int y;
};

static int internal_limit = 100;

int add(int a, int b) {
    return a + b;
}

int distance_sq(struct point p) {
    return p.x * p.x + p.y * p.y;
}
`
	res, err := frontend.ParseSource(src)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	tu, err := Build(res)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	var out strings.Builder
	for _, d := range tu.Decls {
		out.WriteString(Render(res, d))
		out.WriteString("\n")
	}

	dir := t.TempDir()
	cfile := filepath.Join(dir, "module.c")
	if err := os.WriteFile(cfile, []byte(out.String()), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	cmd := exec.Command("gcc", "-std=c89", "-pedantic", "-c", "-o", filepath.Join(dir, "module.o"), cfile)
	if msg, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("gcc -std=c89 failed: %v\n%s\nsource:\n%s", err, msg, out.String())
	}
}
