# Contributing

## Development setup

Install Go 1.27.x, Git, and Make. CI verifies Go 1.26.x and 1.27.x on Linux, macOS, and Windows.

The `go 1.17` directive in `go.mod` is intentional. Do not raise the module baseline as part of routine maintenance.

Install the development tools once:

```sh
make bootstrap
```

This installs pinned versions of actionlint and govulncheck into the Go binary directory and installs GitHub CLI with Homebrew when available. Ensure `$(go env GOPATH)/bin` is on your `PATH`. If Homebrew is unavailable, install `gh` from https://cli.github.com/.

Use `gh auth login` if you need to inspect pull requests or workflow runs with GitHub CLI.

## Checks

Run the complete local check suite before submitting changes:

```sh
make check
```

It runs tests, vet, build, formatting and module-tidiness checks, actionlint, govulncheck, and Git whitespace validation.

Individual targets are available as `make test`, `make vet`, `make build`, `make fmt-check`, `make lint-actions`, and `make vuln`.

## Rendering architecture

Each pattern defines a `pattern.Spec` and a `Draw` function in `cmd/gen/<pattern>/pattern.go`. The explicit registry in `cmd/gen/command.go` builds the CLI commands. Shared code in `pkg/pattern` handles options, validation, seeded random palettes, SVG metadata, `viewBox`, namespaced IDs, and writer errors.

Use `pattern.Render(io.Writer)` when integrating a pattern into another application. Keep geometry in the pattern's `Draw` function and use the restricted `pattern.Canvas` rather than calling SVGO directly.

## Tests and samples

Pattern tests render into memory, check polygon and sizing invariants, and compare output byte-for-byte with the checked-in files in `samples/`. Normal test runs do not modify the repository.

After an intentional rendering change, refresh and review the samples:

```sh
make samples
git diff -- samples
```

Inspect every changed sample before committing it. Never use sample updates merely to hide an unexpected rendering change.

## Adding a pattern

Scaffold the command and tests with:

```sh
go run . scaffold pattern --name <name> --author <author>
```

The scaffolder generates `pattern.go` and `pattern_test.go`. Add the new `Spec` to the registry in `cmd/gen/command.go`, then add README examples and run `make samples` to create the golden SVGs. Update `pkg/scaffold/files.go` when changing conventions that newly generated patterns should follow.

Follow the [artistic guidelines](README.md#guidelines): patterns should be repeatable, scalable, constant across the SVG, use low-count polygons, and include accurate citations where applicable. `docs/dev.md` contains a small sketching example.

## Dependencies

Prefer targeted updates, standard-library replacements, or dependency removal over blanket upgrades. Evaluate compatibility before replacing a library; in particular, the project's SVGO fork has callback-based APIs not available upstream.

After intentional dependency changes, run `go mod tidy` and `make check`.

## Pull requests

Branch from `main` and keep changes scoped. Include relevant test, documentation, and sample updates in the same change. Ensure `make check` passes locally and the GitHub Actions test matrix passes before merging.
