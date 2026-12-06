# SuckC

SuckC is a C-based language with C++-style modern syntax, and a transpiler that
translates `*.suckc` sources into plain C. The target output is a `.c` and a
`.h` pair; `.h` emission is still being built, so today's compiler emits only
`.c`.

It aims to be a universal, cross-compiler, cross-chip C-like language for
embedded and microcontroller development — one codebase that runs across
vendors, SDKs, and MCU toolchains.

The output is meant to be **dropped straight into an existing C/C++ project**.
A SuckC module produces a `.h` and a `.c`, and the two sides are fully
source-compatible: a SuckC module can wrap, call into, and be called by
third-party C and C++ libraries in the same build, with mixed compilation
resolved by the ordinary C compiler. You do not rewrite the vendor code; you
include it as you already do (see "How It Works" and `docs/syntax.md` §7).
`.h` emission is still being built — the current compiler emits only `.c`
(see "Current Status").

## What is SuckC?

SuckC starts from the C language and enriches it with carefully selected
C++-style features — adding and trimming syntax to keep the C-like simplicity
while gaining part of the expressiveness of modern C++.

The features kept are not chosen for breadth; they are the ones that earned
their place over years of embedded C/C++ work — the ergonomics that remove real
friction on microcontrollers without dragging in the C++ runtime, templates, or
build complexity that embedded toolchains handle poorly. The rest of C++ was
deliberately left out (references, `class`, templates, namespaces, exceptions —
`docs/syntax.md` §2-3).

The compiler is **syntax-level only**: it performs pure syntax and
syntax-sugar transformation, and aims to generate **dependency-free** `.c` and
`.h` output. There is no runtime, no ABI, no library requirement.

## Motivation

Most embedded/MCU vendors ship C89 compilers that:

- support only C89 (or a partial superset of it),
- differ from each other in syntax and extensions,
- vary widely in quality,
- are **never updated**.

This fragmentation locks the codebase to the worst common denominator. SuckC
breaks the lock: because the output is plain C, it works with **any** vendor
compiler and SDK — while the source language itself can keep evolving,
independent of vendor support.

## Design Goals

- **Full C/C++ compatibility, source-level mix** — SuckC generates a `.h` and a
  `.c` that sit alongside third-party C/C++ libraries in one build. Existing C
  and C++ code is pulled in as-is (vendored headers, `#include`, C-scope
  regions — `docs/syntax.md` §7); SuckC code calls it and is called by it. The
  transpiler only performs syntax-level and syntax-sugar conversion, so the
  boundary is ordinary C linkage, not a new ABI.
- **Cross-compiler, cross-chip** — generated `.c` / `.h` files compile with
  every mainstream embedded C compiler (C89 and up).
- **One codebase, many targets** — write once, build for any MCU / embedded
  platform.
- **Evolving syntax** — the language iterates at the transpiler level; no
  vendor cooperation required.
- **Simple and C-like** — C++-style ergonomics without C++ complexity.
- **No dedicated IDE or language-server plugin** — because the output is plain
  C with generated `.h`/`.c`, the language reuses the existing C toolchain:
  your current editor's C/C++ support, autocomplete, and debugging all keep
  working against the generated code. The only artifact to maintain is the
  transpiler itself; there is no parallel plugin ecosystem to keep in sync with
  the language. Focus stays on the transpiler, not on re-implementing editor
  tooling.

## How It Works

```
                ┌──► .h ─┐
*.suckc ──► SuckC        ├──► mix with vendor .c/.h ──► any vendor C compiler
            transpiler ──┴──► .c ─┘
                ▲
           ANTLR4 grammar
```

The frontend is generated from ANTLR4 grammar files; the backend emits
self-contained C sources plus the matching header, so a SuckC module is
consumed by other code exactly like a hand-written C library.

## Roadmap

### Phase 1 — Full C/C++ grammar (current)

- Implement the complete target language syntax in a purpose-built ANTLR4 grammar.
- Transpile any `*.suckc` into `.c` and `.h`.
- Note: in this phase the emitted `.c` may still contain C++ constructs
  (whether or not that is reasonable). This is intentional — later phases
  refine the output into pure C.

### Phase 2 — Trim to the target language

- Gradually trim the grammar down to the desired SuckC feature set —
  C core plus the selected C++-style features.
- Ensure the output is pure C, portable across embedded compilers.

### Later — Hardening

- Embedded-oriented validation against real vendor SDKs and compilers.

## Current Status

- **Implementation**: originally written in C++ (ANTLR4 + C++20); the C++
  codebase has been removed and the Go rewrite is underway. The CLI scaffold
  (cobra) is complete; the frontend reads `*.suckc` sources and builds the
  ANTLR4 parse tree; code generation currently emits the `.c` output next to
  each source (Phase 1 identity emission — output still contains C++
  constructs). **`.h` emission is not yet implemented**: the header is the
  planned second output of the same pipeline (see `docs/architecture.md` §8).
- **Frontend**: ANTLR4 grammar — `internal/parser/SuckCLexer.g4`,
  `internal/parser/SuckCParser.g4` (an independent C89 + used-C99 grammar), with
  the Go parser generated into the same package and committed, so the module
  builds without the ANTLR toolchain. Regenerate with
  `go generate ./internal/parser`.
- **Backend**: planned — AST built from the parse tree; scopes tracked via
  `SourceContext`; code emitted by the source generator.
- **Semantic analysis**: `internal/sema` deduces file-scope and block-scope `auto`
  declaration types (two-pass: TU signatures, then body walk with scopes)
  and the backend expands them in the generated `.c`
  (`auto i = 12` → `int i = 12`); `--target-bits 16|32|64` selects the
  target integer width (default: host).

## Documentation

See [docs/index.md](docs/index.md) for an index of the documentation under
`docs/` — the language syntax and naming conventions for users.

## License

Licensed under the [Apache License, Version 2.0](LICENSE).

Copyright 2026 Hong-She Liang &lt;sorn@taorules.com&gt;.

See [NOTICE](NOTICE) for attribution details.

## Build & Run

```bash
go build ./...
go run ./cmd/suckc SuckC.suckc
```

Debug (dump the parse tree):

```bash
go run ./cmd/suckc -d SuckC.suckc
```

Tests:

```bash
go test ./...
```