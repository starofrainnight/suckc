# SuckC

SuckC is a C-based language with C++-style modern syntax, and a transpiler that
translates `*.suckc` sources into plain C — one `.c` and one `.h` per source.

It aims to be a universal, cross-compiler, cross-chip C-like language for
embedded and microcontroller development — one codebase that runs across
vendors, SDKs, and MCU toolchains.

The generated `.h`/`.c` are plain C, meant to be **dropped straight into an
existing C/C++ project**. That is what "compatible" means here: the *output*
compiles as ordinary C, so a SuckC module links into a build alongside
third-party C and C++ libraries, wrapping, calling, and being called through
ordinary C linkage. A SuckC source file is *not* a grab-bag of C/C++ — the
compiler accepts only the SuckC subset below; existing C/C++ code enters a
module the one supported way, inside a `c_scope_begin`/`c_scope_end` region,
which is passed through to the output verbatim (see "How It Works" and
`docs/syntax.md` §7).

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

- **Plain-C output, source-level mix** — the generated `.h` and `.c` are
  ordinary C that sit alongside third-party C/C++ libraries in one build.
  Existing C and C++ code is pulled in as-is *inside a C-scope region*
  (vendored headers, `#include` — `docs/syntax.md` §7), where it is passed
  through verbatim and compiled by the vendor toolchain; outside those
  regions SuckC accepts only the SuckC subset, never arbitrary C/C++. The
  transpiler performs syntax-level and syntax-sugar conversion only, so the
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
  ANTLR4 parse tree; code generation emits a `.c` and a `.h` next to each
  source (Phase 1 identity emission for the `.c` — output may still contain
  C++ constructs). The `.h` carries the file-scope interface (typedefs, struct
  and union definitions, function prototypes, extern variable declarations),
  extracted from the same parse tree (see `docs/architecture.md` §5.4).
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