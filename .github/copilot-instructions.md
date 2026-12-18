# Development Guidelines

This document contains the critical information about working with the project codebase.
Follows these guidelines precisely to ensure consistency and maintainability of the code.

## Stack

- Language: Go (Go 1.27+)
- Framework: Go standard library only; this module has zero external dependencies, and its tests and examples use none either
- Testing: Go's built-in testing package, with fuzzing and benchmarks
- Lint: golangci-lint, with the linters `.golangci.yaml` enables, in the pull request workflow
- Dependency Management: Go modules
- Version Control: Git
- Documentation: go doc, and docs/
- Code Review: Pull requests on GitHub
- CI/CD: GitHub Actions

## Project Structure

Since this is a library build in native go, the files are mostly organized following the standard Go project layout with some additional folders for specific functionalities.

- Library files are located in the root directory: heredoc.go (Doc, Docf, AppendDoc), margin.go (Margin), doc.go (package documentation).
- dot/ holds the short names for a dot import.
- reference_test.go holds the implementation of github.com/MakeNowJust/heredoc/v2, with its MIT license: the oracle of the tests. Never edit it.
- example_test.go contains runnable examples, shown on pkg.go.dev.
- examples/ contains complete programs, one package main per directory, each with a test of its exact output.
- benchmark_test.go compares the package with the reference.
- docs/ contains additional documentation.
- .github/ contains GitHub-specific files such as workflows for CI/CD.
- .gitignore specifies files and directories to be ignored by Git.
- .vscode/ contains Visual Studio Code configuration files.
- LICENSE is the license file for the project.
- README.md provides an overview of the project, installation instructions, usage examples, and other relevant information.
- go.mod manages the module; there is no go.sum because there are no dependencies.
- \*.go files contain the main source code of the library.
- \*\_test.go files contain the test cases for the library.

## Code Style

- Follow Go's idiomatic style defined in
  - #fetch https://google.github.io/styleguide/go/guide
  - #fetch https://google.github.io/styleguide/go/decisions
  - #fetch https://google.github.io/styleguide/go/best-practices
  - #fetch https://golang.org/doc/effective_go.html
- Use meaningful names for variables, functions, and packages.
- Keep functions small and focused on a single task.
- Use comments to explain complex logic or decisions.
- don't use `interface{}` instead use `any` for better readability.

## Invariants

Compatibility and performance are the purpose of this library. Keep these true:

- `Doc` and `Docf` return what github.com/MakeNowJust/heredoc/v2 returns, for every input: `FuzzDoc` and `TestDocRandomMatchesReference` must stay green. New behaviour goes into new functions.
- `Doc` and `Margin` allocate nothing when the result is a substring of the input, and exactly once otherwise: `TestDocAllocations`, `TestMarginAllocations`.
- `AppendDoc` allocates nothing when the destination has the capacity: `TestAppendDocDoesNotAllocateWithCapacity`.
- The allocation is exactly the result's size: `TestDocSizesExactly`.
- Only ASCII spaces and tabs are ever removed, so valid UTF-8 stays valid.
- No function keeps state: every one is safe for concurrent use.
- Zero external dependencies, in the package, tests and examples: `TestNoDependencies`, and the CI step that checks `go list -m all` and `go list -deps -test ./...`.

## Testing

- Table-driven tests; `-race` always: `go test -race ./...`.
- Run the fuzz targets after changing behaviour: `go test -run '^$' -fuzz '^FuzzDoc$' -fuzztime 60s .`.
- Measure before and after a change with `go test -run '^$' -bench . -benchmem -count 10` and benchstat.
- Coverage is gated at 95% (`.testcoverage.yml`).
