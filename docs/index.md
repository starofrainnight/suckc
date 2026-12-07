# Documentation Index

Index of documents under `docs/`.

## User-facing

- [syntax.md](syntax.md) — SuckC language syntax rules. Reference for users;
  records only the rules that differ from or extend the C89 base grammar.
- [naming-conventions.md](naming-conventions.md) — SuckC identifier naming
  style. A convention layer (not enforced by the grammar) applied to every
  kind of identifier.

## Contributor-facing

- [architecture.md](architecture.md) — SuckC compiler architecture: package
  layout, the `.suckc` → `.c` pipeline, and each component's responsibilities.
  Read this first before working on the compiler internals.
- [roadmap.md](roadmap.md) — what works today, the open gaps (most notably
  the missing SuckC-specific sugar and the C++ leaks in emitted `.c`), and
  the suggested order of work. Planning input, not a milestone promise.
