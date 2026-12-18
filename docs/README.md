# 📚 heredoc — documentation

Reference documentation for `github.com/slashdevops/heredoc`, a Go library
that turns indented raw string literals into here-documents. It is inspired by
and compatible with
[github.com/MakeNowJust/heredoc](https://github.com/MakeNowJust/heredoc). The
API reference and runnable examples are on
[pkg.go.dev](https://pkg.go.dev/github.com/slashdevops/heredoc), and complete
programs are in [examples/](../examples/README.md).

> 🪶 **Zero external dependencies.** The module imports nothing but the Go
> standard library, in its package, tests and examples alike, and CI fails
> any change that adds a dependency.

## 📦 Install and update

```bash
go get github.com/slashdevops/heredoc@latest      # install
go get -u github.com/slashdevops/heredoc@latest   # update to the latest release
go list -m -u github.com/slashdevops/heredoc      # is there a newer version?
```

Every option (pinning, patch updates, Dependabot, vendoring) is in the
[README](../README.md#-install-and-update).

## 🗺️ Reading order

```mermaid
flowchart LR
    A["🏗️ architecture.md<br/>what the pieces are"] --> B["⚙️ how-it-works.md<br/>the rules and the algorithm"]
    B --> C["🧑‍💻 usage.md<br/>use it in a program"]
    B --> D["⚡ performance.md<br/>what it costs"]
    B --> E["🌍 compatibility.md<br/>what it is equal to"]
    E --> F["🔁 migration.md<br/>switch to it"]
    C --> G["🧪 examples/<br/>complete, tested programs"]
```

| | Document | Read it to… |
| --- | --- | --- |
| 🏗️ | [architecture.md](architecture.md) | see the package layout, the API surface, how data flows through a call, and why it is built that way |
| ⚙️ | [how-it-works.md](how-it-works.md) | know exactly what `Doc` and `Margin` return, and how they do it in two passes and one allocation |
| 🧑‍💻 | [usage.md](usage.md) | apply it: CLI help and errors, SQL, templates, generated code, golden tests, reused buffers |
| 🌍 | [compatibility.md](compatibility.md) | rely on it: parity with MakeNowJust/heredoc, Go versions, platforms, and how other languages define here-documents |
| 🧪 | [../examples/README.md](../examples/README.md) | run complete programs: CLI help, SQL, templates, code generation, a zero-allocation HTTP handler, margins, errors, golden tests |
| 🔁 | [migration.md](migration.md) | move from MakeNowJust/heredoc, `strings.TrimSpace`, `dedent` libraries or hand-written helpers |
| ⚡ | [performance.md](performance.md) | see the benchmarks and what each one means for your program |

## 🧠 The idea in one picture

```mermaid
flowchart LR
    subgraph src["🧑‍💻 your code"]
        L["raw string literal,<br/>indented with the code"]
    end
    subgraph lib["📦 heredoc"]
        S["🔎 scan<br/>smallest indentation,<br/>exact size"]
        R["✂️ render<br/>copy each line<br/>without it"]
    end
    L --> S --> R --> T["✅ the text you meant"]
    S -. "nothing to remove" .-> T
```

One pass finds what to remove and how long the result is; a second copies
each line without it into one allocation of exactly that size. When nothing
is removed, the result is a substring of the input and nothing is allocated.
