# 🛠️ Contributing

`heredoc` is [Apache 2.0 licensed](LICENSE) and accepts contributions through
GitHub pull requests. Improvements to documentation and issues are as welcome
as code.

> [!IMPORTANT]
> Two things are not negotiable: **compatibility** (`Doc` returns what
> `github.com/MakeNowJust/heredoc/v2` returns, for every input) and
> **performance** (no new allocation, no regression in the benchmarks). A
> change to behaviour goes into a new function, never into `Doc`.

## 🔄 How a change gets in

```mermaid
flowchart LR
    I["💬 issue or discussion"] --> B["🌿 branch from main"]
    B --> T["🧪 test first<br/>(red, then green)"]
    T --> C["✍️ commit -s<br/>(DCO)"]
    C --> P["📬 pull request"]
    P --> CI{"⚙️ checks<br/>zero dependencies · race tests on 3 OSes · 386<br/>18 platforms · fuzz · lint · coverage ≥ 95% · CodeQL · DCO"}
    CI -- pass --> R["👀 review"] --> M["✅ merge"]
    CI -- fail --> T
```

## ✍️ Developer Certificate of Origin

Every commit must be signed off under the [DCO](DCO.md): `git commit -s`. The
sign-off uses your real name; the maintainer checks it against your GitHub
profile before merging.

## 🧪 Running the checks locally

Prerequisites: [Go](https://go.dev/dl/) 1.27 or newer, and
[golangci-lint](https://golangci-lint.run/) v2.

```bash
go vet ./...
golangci-lint run ./...
go test -race -coverprofile=coverage.txt -covermode=atomic ./...

# after changing Doc, AppendDoc or the scan
go test -run '^$' -fuzz '^FuzzDoc$' -fuzztime 60s .

# after changing Margin
go test -run '^$' -fuzz '^FuzzMarginPrefix$' -fuzztime 30s .

# 32-bit (Linux, or any OS with GOOS=linux and a 386 runner)
GOARCH=386 go test ./...

# measure before and after a change
go test -run '^$' -bench . -benchmem -count 10
```

## ✅ What makes a pull request easy to accept

- A described problem, and a test that fails without the change.
- Tests for the new code, table-driven where it fits, passing under `-race`.
- `FuzzDoc` still passes: `Doc` equals the reference in
  [reference_test.go](reference_test.go). Do not edit the reference.
- No new allocation, and benchmarks that do not regress, with `benchstat`
  output in the pull request.
- No new dependency: the module has zero external dependencies, and keeps
  them at zero in the package, its tests and its examples.
  `TestNoDependencies` and the "Zero external dependencies" CI step enforce
  it.
- A new feature comes with an example: a test-checked `Example` in
  `example_test.go`, and for a whole use case a program under
  [examples/](examples/README.md) with a test of its exact output.
- The [invariants](DEVELOPMENT_GUIDELINES.md#invariants) still hold.
- Exported identifiers documented; docs and examples updated with behaviour.
- [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) and the
  [Google Go Style Guide](https://google.github.io/styleguide/go/guide).

### 📝 Commit messages

Follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/):
`feat:`, `fix:`, `docs:`, `perf:`, `test:`, `chore:`. Explain *why* in the
body.

## 📚 Understanding the code

Start with [docs/architecture.md](docs/architecture.md), then
[docs/how-it-works.md](docs/how-it-works.md).

## 🤝 Code of Conduct

This project follows the [Code of Conduct](CODE_OF_CONDUCT.md).
