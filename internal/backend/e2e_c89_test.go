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
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/starofrainnight/suckc/internal/ast"
	"github.com/starofrainnight/suckc/internal/frontend"
	"github.com/starofrainnight/suckc/internal/sema"
)

// TestSamplesCompileC89 is the end-to-end gate: every .suckc sample is run
// through the full pipeline (sema + lowering + generate) and both the emitted
// .c and .h must compile as strict C89. It ties the emitter and the lowering
// pass to the project's promise of plain-C output.
func TestSamplesCompileC89(t *testing.T) {
	if _, err := exec.LookPath("gcc"); err != nil {
		t.Skip("gcc not available")
	}
	samples, err := filepath.Glob("../../testdata/samples/*/*.suckc")
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	if len(samples) == 0 {
		t.Fatal("no samples found under testdata/samples")
	}
	for _, sample := range samples {
		sample := sample
		t.Run(filepath.Base(sample), func(t *testing.T) {
			res, err := frontend.ParseFile(sample)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			subs, err := sema.Analyze(res, sema.Options{FileName: sample})
			if err != nil {
				t.Fatalf("sema: %v", err)
			}
			for idx, text := range Lower(res) {
				subs[idx] = text
			}
			csrc, err := Generate(res, subs)
			if err != nil {
				t.Fatalf("generate .c: %v", err)
			}
			tu, err := ast.Build(res)
			if err != nil {
				t.Fatalf("build ast: %v", err)
			}
			htext, err := GenerateHeaderFromAST(res, tu, subs, "")
			if err != nil {
				t.Fatalf("generate .h: %v", err)
			}

			dir := t.TempDir()
			writes := map[string]string{
				"sample.c": csrc,
				"sample.h": htext,
			}
			for name, body := range writes {
				path := filepath.Join(dir, name)
				if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
					t.Fatalf("write %s: %v", name, err)
				}
				cmd := exec.Command("gcc", "-std=c89", "-pedantic", "-fsyntax-only", "-I", dir, path)
				if msg, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%s does not compile as C89: %v\n%s\n---\n%s", name, err, msg, body)
				}
			}
		})
	}
}
