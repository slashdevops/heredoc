# 🧪 Examples

Runnable programs that use `github.com/slashdevops/heredoc` the way real code
does. Each one is a `package main` with a test that checks its exact output,
so an example that stops matching the library fails CI.

🪶 Like the library, every example uses the **Go standard library only**: no
example adds a dependency to the module.

```bash
go run ./examples/cli-usage -h       # ▶️ run one
go test ./examples/...               # ✅ check them all
go test -run '^$' -bench . -benchmem ./examples/...   # ⚡ benchmarks
```

| | Example | Shows | Functions |
| --- | --- | --- | --- |
| 💻 | [cli-usage](cli-usage/main.go) | Help text of a command-line tool, with `flag` | `Docf` |
| 🗃️ | [sql-queries](sql-queries/main.go) | Readable SQL in Go source, computed once at start-up | `Doc`, `Margin` |
| 🧾 | [text-template](text-template/main.go) | A `text/template` source dedented before parsing | `Doc` |
| 🏭 | [code-generation](code-generation/main.go) | Generating Go source, validated with `go/format` | `Docf` |
| 🧱 | [append-buffer](append-buffer/main.go) | An HTTP handler rendering into a pooled buffer with no allocation | `AppendDoc` |
| 📐 | [margin](margin/main.go) | YAML with leading spaces, a Markdown table, formatted columns | `Margin`, `MarginPrefix`, `Marginf` |
| ❗ | [error-messages](error-messages/main.go) | Actionable multi-line errors that keep `errors.Is`/`errors.As` | `Docf` |
| 🧪 | [golden-test](golden-test/main_test.go) | Expected test output written as it prints | `Doc` |
| 🔹 | [dot-import](dot-import/main.go) | The short names of package `dot` | `D`, `Df`, `M` |

```mermaid
flowchart LR
    subgraph doc["📜 Doc · Docf"]
        CLI["💻 cli-usage"]
        SQL["🗃️ sql-queries"]
        TPL["🧾 text-template"]
        GEN["🏭 code-generation"]
        ERR["❗ error-messages"]
        GLD["🧪 golden-test"]
    end
    subgraph app["🧱 AppendDoc"]
        BUF["🧱 append-buffer"]
    end
    subgraph mar["📐 Margin"]
        MAR["📐 margin"]
        SQL2["🗃️ sql-queries"]
    end
    subgraph dt["🔹 dot"]
        DOT["🔹 dot-import"]
    end
```

## 💻 cli-usage

The help text reads as it prints, indented with the function that prints it.
`%[1]s` reuses the program name.

```bash
$ go run ./examples/cli-usage -h
greet v1.2.3: say hello, politely.

Usage:
  greet [flags]

Flags:
  -name string   who to greet (default "world")
  -times int     how many times (default 1)
  -h             show this help

Examples:
  greet -name gopher
  greet -name gopher -times 3
```

## 🗃️ sql-queries

Queries are package-level variables, dedented once at initialisation. `Doc`
keeps the alignment of the clauses; `Margin` keeps leading spaces that `Doc`
would remove as common indentation; a query that starts on the first line of
the literal keeps that line as written.

```bash
$ go run ./examples/sql-queries
-- active users
SELECT id, name, email
  FROM users
 WHERE active = true
   AND created_at > $1
 ORDER BY name
...
```

## 🧾 text-template

The template source is dedented before `template.Parse`, so the template is
indented with the code, and the report keeps its own layout.

```bash
$ go run ./examples/text-template
Deployment report: checkout v2.4.0
============================================

  - eu-west-1  ✅ healthy
  - us-east-1  ✅ healthy
  - ap-south-1 ❌ failing

Notes:
  ap-south-1 rolled back automatically.
```

## 🏭 code-generation

A generator writes Go source from templates that look like the code they
produce, then runs `go/format.Source`, which both formats the result and
rejects invalid Go before it reaches a build.

## 🧱 append-buffer

An HTTP handler renders its body with `AppendDoc` into a buffer from a
`sync.Pool`. The test proves rendering allocates nothing, and the benchmarks
compare it with `Doc` and string concatenation:

| Benchmark | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| 🟢 `RenderStatus`: `AppendDoc` into a pooled buffer | 37 | 0 | 0 |
| 🟠 `RenderStatusString`: `Doc` + concatenation | 89 | 464 | 2 |

## 📐 margin

```bash
$ go run ./examples/margin
  # nested under the caller's key
  replicas: 3
  image: nginx:1.27

| Function | Allocations |
|----------|-------------|
| Doc      | 0 or 1      |
| Margin   | 0 or 1      |

service   port
api       8080
```

## ❗ error-messages

An error type whose `Error` method uses `Docf` for a message that explains
how to fix the problem, with `Unwrap` so `errors.Is(err, fs.ErrNotExist)`
and `errors.As` still work.

## 🧪 golden-test

A table test whose expected output is a here-document: the box-drawn table
in the test looks exactly like what `render` prints.

## 🔹 dot-import

`D`, `Df`, `M` and `Mf` from `github.com/slashdevops/heredoc/dot`, for tests
and small programs where a dot import reads best.
