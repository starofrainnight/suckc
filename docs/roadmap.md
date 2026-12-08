# Roadmap and Gap Analysis

This document records what SuckC can do **today**, what is **missing**, and
the order in which the gaps are worth closing. It is a snapshot taken from a
working-tree inspection (build, tests, and a real transpile of the tracked
sample), not a promise of milestones. Treat it as planning input — revise it
as the code moves.

## 1. What works today (measured)

Verified by running the compiler on `testdata/samples/full/SuckC.suckc`:

- Input `*.suckc` → output `*.c` **and** `*.h` in one pass.
- `auto` deduction at block scope and for simple file-scope pointers:
  `auto *ff = &a` → `int *ff`, `auto i = 0` → `int i`,
  `auto j = 0.17` → `float j`.
- C-scope region markers (`#pragma c_scope_begin` / `c_scope_end`) are
  erased; the region body passes through unchanged.
- `extern "C" { ... }` wrappers are erased, members emitted.
- `.h` is generated from a declaration-granularity AST (include guard +
  file-scope declarations, function definitions reduced to prototypes,
  initializers stripped to `extern` declarations).
- Test suite: `go build ./...` and `go test ./...` are green; `go vet`
  reports only pre-existing unreachable-code warnings inside the generated
  `internal/parser/suckc_parser.go`.

## 2. The central gap: no SuckC-specific sugar

The project goal is a **simplified subset distilled from embedded C/C++
experience plus self-designed, C-compatible sugar**. Today the only real
transformation is `auto` deduction — which is already a C++ feature, not a
SuckC invention. Everything else is pass-through. **Not one piece of
SuckC-original syntax exists in the code yet.** This is the largest hole
between the stated goal and the implementation.

Consequences:

- The tool currently behaves like a *fragile C++-subset preprocessor*, not a
  language with its own value proposition for embedded work.
- The "distilled from years of embedded practice" rationale is not visible
  anywhere in the grammar or the transform pipeline.

Closing this gap is a **design task first** (choosing the sugar), then an
implementation task (grammar rule + sema check + C89 lowering + docs + test)
per feature.

## 3. The hard blocker: emitted `.c` is not valid C

A real transpile of the tracked sample still leaks C++ into the `.c`/`.h`:

| Leak in output | Why it breaks a C compiler |
|---|---|
| `typedef Kknd::aaa kknd2;` | `::` is not C; and `Kknd` is undeclared (its `class` is commented out in the source) |
| `using func_type2 = void (*)(int a);` | `using` aliases are C++ only |
| `int c[]{0, 1};` | list-initializer without `=` is C++ only |

So `gcc -std=c89` on the current sample output fails. Until these are
lowered, the "drop straight into an existing C project" promise is unmet.

Lowering targets (each is a normal Phase-1 transform):

- `using X = T;` → `typedef T X;` — **done** (`internal/backend/lower.go`).
- `int c[]{0,1}` → `int c[] = {0,1}` — **done**.
- `// comment` → `/* comment */` (C89 rejects `//`) — **done**.
- `enum E : int { ... }`, C++ struct spellings → C89 equivalents — **open**.
- `namespace` / `class` / templates → **error**, not pass-through (already
  rejected inside regions; must also be rejected or lowered outside).

The three done forms are pinned by `internal/backend/lower_test.go` and by an
end-to-end gate (`internal/backend/e2e_c89_test.go`) that runs every
`testdata/samples/*/*.suckc` through the pipeline and requires the emitted
`.c` and `.h` to pass `gcc -std=c89 -pedantic`.

## 4. Other gaps

- **`auto` coverage.** Only simple assignments and pointer initializers.
  Missing: arrays, expression results, `auto&&`, multi-declarator lists,
  function-scope `auto` returning references.
- **Stale docs.** README still describes the backend as "planned" even
  though it is built and wired.
- **Sample corpus is thin.** One tracked sample. A "must compile under
  `gcc -std=c89`" golden gate now exists (`e2e_c89_test.go`), but more
  samples are needed to exercise it.
- **No typedef table.** Names spelled like SuckC keywords can be declared
  but not used as types (documented limitation); `::`-qualified type names
  are not resolved.
- **`go vet` noise.** 209 warnings all inside the generated parser file;
  consider excluding generated code from vet.
- **Diagnostics.** Region line-marker mapping and error quality have room to
  improve.

## 5. Suggested order

1. **P0 — make the output genuinely C** (Section 3) — **mostly done**. The
   C++→C lowering pass (`internal/backend/lower.go`) and the per-sample
   `gcc -std=c89` end-to-end gate (`internal/backend/e2e_c89_test.go`) are in
   place; `using`, braced-init, and `//` comments are lowered. Remaining: the
   `::`/`enum E : int`/`namespace`/`class` forms — lower or error them.
2. **P1 — design and ship the first SuckC sugar** (Section 2). Pick a small
   initial set aimed at embedded pain points (e.g. peripheral-register
   declarations, typed bitfields, a `for each` form), then implement each as
   grammar + sema + C89 lowering + docs + test. This is where the project
   stops being "half a C++" and becomes SuckC.
3. **P2 — engineering hygiene**: fix stale docs, expand the sample corpus
   with compile-checked golden tests, add a typedef table, quiet `go vet`.

## 6. Bottom line

The AST work (Phase 2 start) and the `.h` generator are solid foundations,
and the typedef grammar is now permissive enough for real headers. But the
project's *reason to exist* — a distilled, C-compatible, embedded-flavored
language with its own sugar — has **no code yet**, and the current output
does not even compile as plain C. Fix the C validity first; then build the
sugar. Everything else is secondary.
