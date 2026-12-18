# 🏗️ Architecture

`heredoc` is one small package with no state and **zero external
dependencies**: every function takes a string and returns text, using the Go
standard library only. What there is to design is the order of work, so that a
call reads its input as few times as possible and allocates once at most.

## 📦 Package layout

```mermaid
flowchart TB
    subgraph mod["📦 module github.com/slashdevops/heredoc (stdlib only)"]
        subgraph root["package heredoc"]
            DOC["📜 heredoc.go<br/>Doc · Docf · AppendDoc<br/>scan · render"]
            MAR["📐 margin.go<br/>Margin · Marginf · MarginPrefix"]
            PKG["📘 doc.go<br/>package documentation"]
        end
        subgraph dot["package dot"]
            D["🔹 dot.go<br/>D · Df · M · Mf"]
        end
        subgraph examples["🧪 examples/ (package main each)"]
            EX["cli-usage · sql-queries · text-template<br/>code-generation · append-buffer · margin<br/>error-messages · golden-test · dot-import"]
        end
        subgraph tests["🧪 tests (package heredoc)"]
            REF["reference_test.go<br/>MakeNowJust/heredoc/v2, the oracle"]
            T["heredoc_test.go · margin_test.go<br/>tables, randomized, fuzz, allocations"]
            B["benchmark_test.go"]
            X["example_test.go"]
        end
    end
    D --> DOC
    D --> MAR
    EX --> DOC
    EX --> MAR
    EX --> D
    T --> REF
    B --> REF
```

| File | Holds | Notes |
| --- | --- | --- |
| `heredoc.go` | `Doc`, `Docf`, `AppendDoc` and their engine, `scan` and `render` | The only file with performance-sensitive code |
| `margin.go` | `Margin`, `Marginf`, `MarginPrefix`, `DefaultMarginPrefix` | Kotlin's `trimMargin` for Go |
| `doc.go` | The package documentation shown on pkg.go.dev | |
| `dot/dot.go` | `D`, `Df`, `M`, `Mf` for a dot import | Drop-in for `github.com/MakeNowJust/heredoc/v2/dot` |
| `reference_test.go` | The implementation of `github.com/MakeNowJust/heredoc/v2`, with its MIT license | Test code only: the oracle and the benchmark baseline, copied so that nothing is imported |
| `benchmark_test.go`, `dot/benchmark_test.go` | Benchmarks against the reference, by size, lines and indentation | See [performance.md](performance.md) |
| `examples/*/main.go` | Complete programs, each with a test of its exact output | See [examples/README.md](../examples/README.md) |

## 🧰 API surface

```mermaid
classDiagram
    direction LR
    class heredoc {
        <<package>>
        +DefaultMarginPrefix string
        +Doc(raw string) string
        +Docf(raw string, args ...any) string
        +AppendDoc(dst []byte, raw string) []byte
        +Margin(raw string) string
        +Marginf(raw string, args ...any) string
        +MarginPrefix(raw, prefix string) string
    }
    class dot {
        <<package>>
        +D(raw string) string
        +Df(raw string, args ...any) string
        +M(raw string) string
        +Mf(raw string, args ...any) string
    }
    class layout {
        <<internal>>
        text string
        head string
        body string
        indent int
        size int
        render(dst []byte, ends *lineEnds)
    }
    class lineEnds {
        <<internal>>
        n int
        end [64]uint32
    }
    dot ..> heredoc : calls
    heredoc ..> layout : scan returns
    layout ..> lineEnds : reads
```

| | Function | Built on | Use it when |
| --- | --- | --- | --- |
| 📜 | `Doc` | `scan` + `render` | You want a `string`, and the indentation is the code's |
| 🧾 | `Docf` | `Doc` + `fmt.Sprintf` | The text has `%` verbs |
| 🧱 | `AppendDoc` | `scan` + `render` | You assemble output in a `[]byte` you reuse |
| 📐 | `Margin` / `Marginf` | `MarginPrefix` | Every line of the text starts with spaces, or an editor re-indents it |
| 🔧 | `MarginPrefix` | | `\|` is part of your text |

## 🔄 Data flow of a `Doc` call

```mermaid
sequenceDiagram
    autonumber
    participant C as 🧑‍💻 caller
    participant D as 📜 Doc
    participant S as 🔎 scan
    participant R as ✂️ render
    participant H as 🧠 heap
    C->>D: Doc(raw)
    D->>S: scan(raw, &ends)
    Note over S: one pass over the lines:<br/>smallest indentation, line count,<br/>blank lines by length, first 64 line ends
    alt nothing to remove, or no line with content
        S-->>D: layout{text: substring of raw}
        D-->>C: substring, 0 allocations
    else lines to dedent
        S-->>D: layout{head, body, indent, size}
        D->>H: make([]byte, size)
        D->>R: render(buf, &ends)
        Note over R: copy each line without<br/>its first indent bytes
        R-->>D: buf filled exactly
        D-->>C: string sharing buf, 1 allocation
    end
```

`AppendDoc` is the same flow with the caller's slice: `slices.Grow` replaces
`make`, so a buffer with room makes the call free of allocations.

## 🧭 Design decisions

| | Decision | Why |
| --- | --- | --- |
| 🔁 | `Doc` reproduces `MakeNowJust/heredoc/v2` exactly, quirks included | Migration must be an import swap with no output change. Friendlier behaviour goes into new functions (`Margin`), never into `Doc` |
| 📏 | Exact-size allocation | The result of `Doc` often lives for the whole program (help text, queries). An upper bound would keep the removed indentation's bytes allocated for as long |
| 🔎 | Count blank lines by length during the scan | A blank line loses the indentation only when it is that long, and the indentation is known only at the end. Counting lengths 0 to 31 one by one gives the exact size without a third pass; deeper indentation re-measures blank lines |
| 🧠 | Remember the first 64 line ends on the stack | Finding a newline is most of the work. Remembering where they are saves `render` the search for typical documents, at 256 bytes of stack. Longer documents fall back to searching |
| 🪶 | Return a substring when nothing is removed | A document with no indentation, or none to remove, costs a scan and no allocation |
| 🧵 | No state, no cache, no pool | Every function is pure, safe for concurrent use, and has nothing to configure or leak |
| 🧩 | `unsafe.String` over the result buffer | The same zero-copy conversion `strings.Builder` makes. The buffer is written once, fully, and never again |
| 🪶 | Zero external dependencies | Nothing to audit or update, for users, tests and examples alike. Enforced three ways: `TestNoDependencies` (go.mod requires nothing, no go.sum), and CI checks that `go list -m all` lists only this module and `go list -deps -test ./...` only the standard library and this module |

## 🧪 How correctness is checked

```mermaid
flowchart LR
    REF["📚 reference_test.go<br/>MakeNowJust/heredoc/v2"]
    TAB["📋 table tests<br/>every rule and quirk"]
    RND["🎲 5 000 random documents<br/>many lines, deep indentation"]
    FUZ["🐛 FuzzDoc · FuzzMarginPrefix<br/>in CI on every pull request"]
    ALL["📉 allocation tests<br/>0 and 1, as documented"]
    TAB --> REF
    RND --> REF
    FUZ --> REF
    TAB & RND & FUZ & ALL --> OK["✅ Doc == reference, for every input"]
```

Coverage is 100% of statements, gated at 95% in CI
([.testcoverage.yml](../.testcoverage.yml)).
