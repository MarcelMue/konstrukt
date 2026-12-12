# AGENTS.md

Guidance for coding agents working in this repository.

## Project overview

Konstrukt is a Go CLI for generating concrete-art SVG patterns.

- `main.go` is the application entry point.
- `cmd/gen/command.go` contains the explicit pattern registry.
- `cmd/gen/<pattern>/pattern.go` contains each pattern's `Spec` and geometry; `pattern_test.go` contains its golden cases.
- `pkg/pattern/` provides `Spec`, `Options`, the restricted polygon `Canvas`, seeded palettes, and `Render(io.Writer)`.
- `pkg/scaffold/files.go` contains templates for newly scaffolded patterns. Update these templates when changing shared conventions.
- `samples/` contains checked-in SVG examples linked from `README.md`.

## Toolchain and dependencies

- Use Go 1.27.x for local development. CI tests Go 1.26.x and 1.27.x on Linux, macOS, and Windows.
- The `go 1.17` directive in `go.mod` is intentional. Do not raise the module's Go baseline unless explicitly requested.
- Do not perform blanket dependency upgrades. Prefer targeted updates, standard-library replacements, or dependency removal after evaluating the impact.
- Use standard-library error handling. Do not reintroduce `microerror` or `micrologger`.
- Cobra remains the CLI framework.
- `github.com/marcelmue/svgo` has callback-based APIs that are not drop-in compatible with upstream `ajstarks/svgo`. Do not replace it without accounting for those differences.
- Run `go mod tidy` after intentional dependency changes.

## Validation

Run `make bootstrap` once to install the development tools, then run `make check` after code changes. The check target covers tests, vet, build, formatting, module tidiness, actionlint, govulncheck, and Git whitespace validation.

Do not claim that GitHub Actions passed without checking the actual workflow run.

## Tests and samples

Pattern tests render into memory, check polygon and sizing invariants, and compare output byte-for-byte with checked-in samples. Normal test runs do not modify the repository.

After an intentional rendering change, run `make samples` and review every resulting diff in `samples/`. Never refresh samples merely to hide an unexpected rendering change. Do not include regenerated samples in unrelated commits.

See `CONTRIBUTING.md` for the canonical development workflow.

## Adding or changing patterns

Scaffold a new pattern with:

```sh
go run . scaffold pattern --name <name> --author <author>
```

Follow the artistic guidelines in `README.md`: patterns should be repeatable, scalable, constant across the SVG, use low-count polygons, and include accurate citations where applicable.

When adding a pattern, register its `Spec` in `cmd/gen/command.go`, add README examples, and run `make samples`. Use the restricted `pattern.Canvas`; keep geometry in the pattern's `Draw` function and use seeded randomization when reproducibility matters. Keep changes scoped and avoid unrelated cleanup.

## Git and GitHub workflow

- The default branch is `main`.
- Create a feature branch before committing if currently on `main`.
- Commit only when explicitly asked. Use a concise commit message.
- Do not add AI co-author or attribution lines unless explicitly requested.
- Never push without explicit approval.
- Do not commit secrets, local settings, or generated binaries.
- Leave unrelated files and user changes untouched.
