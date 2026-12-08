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

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/starofrainnight/suckc/internal/ast"
	"github.com/starofrainnight/suckc/internal/backend"
	"github.com/starofrainnight/suckc/internal/frontend"
	"github.com/starofrainnight/suckc/internal/sema"
)

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "suckc",
		Short:   "SuckC language transpiler",
		Version: "0.1.0",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			file := args[0]
			info, err := os.Stat(file)
			if err != nil {
				return fmt.Errorf("file not found: %s", file)
			}
			if info.IsDir() {
				return fmt.Errorf("file not found: %s", file)
			}
			debug, _ := cmd.Flags().GetBool("debug")

			result, err := frontend.ParseFile(file)
			if err != nil {
				return fmt.Errorf("parse %s: %w", file, err)
			}

			if debug {
				fmt.Println(result.Tree.ToStringTree(result.Tree.GetParser().GetRuleNames(), result.Tree.GetParser()))
				return nil
			}

			bits, err := cmd.Flags().GetInt("target-bits")
			if err != nil {
				return err
			}
			if bits != 16 && bits != 32 && bits != 64 {
				return fmt.Errorf("invalid --target-bits %d (must be 16, 32, or 64)", bits)
			}

			subs, err := sema.Analyze(result, sema.Options{TargetBits: bits, FileName: file})
			if err != nil {
				return err
			}
			for idx, text := range backend.Lower(result) {
				subs[idx] = text
			}

			src, err := backend.Generate(result, subs)
			if err != nil {
				return fmt.Errorf("generate %s: %w", file, err)
			}

			tu, err := ast.Build(result)
			if err != nil {
				return fmt.Errorf("build AST %s: %w", file, err)
			}

			stem := strings.TrimSuffix(file, filepath.Ext(file))
			outC := stem + ".c"
			if err := os.WriteFile(outC, []byte(src), 0o644); err != nil {
				return fmt.Errorf("write %s: %w", outC, err)
			}

			hdr, err := backend.GenerateHeaderFromAST(result, tu, subs, filepath.Base(stem))
			if err != nil {
				return fmt.Errorf("generate header %s: %w", file, err)
			}
			outH := stem + ".h"
			if err := os.WriteFile(outH, []byte(hdr), 0o644); err != nil {
				return fmt.Errorf("write %s: %w", outH, err)
			}

			fmt.Printf("suckc: %s: generated %s and %s\n", file, outC, outH)
			return nil
		},
	}
	cmd.Flags().BoolP("debug", "d", false, "dump the parse tree")
	cmd.Flags().Int("target-bits", strconv.IntSize,
		"target integer width in bits: 16, 32, or 64 (default: host)")
	return cmd
}

func main() {
	if err := newRootCmd().Execute(); err != nil {
		os.Exit(1)
	}
}
