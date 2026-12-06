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

// Package parser holds the ANTLR4 grammar for the SuckC language and the
// Go code generated from it.
//
// Regenerate the parser after editing the grammar files:
//
//	go generate ./internal/parser
//
// The generated *.go files are committed so that the module builds without
// requiring the ANTLR toolchain.
package parser

//go:generate antlr4 -Dlanguage=Go -visitor -no-listener -o . SuckCLexer.g4 SuckCParser.g4
