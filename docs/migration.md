# 🔁 Migration

## 📦 From github.com/MakeNowJust/heredoc/v2

`heredoc` is inspired by
[github.com/MakeNowJust/heredoc](https://github.com/MakeNowJust/heredoc) and
returns the same output, so the migration changes import paths and nothing
else.

```mermaid
flowchart LR
    A["1️⃣ rewrite imports"] --> B["2️⃣ go get + go mod tidy"]
    B --> C["3️⃣ go test ./..."]
    C --> D["4️⃣ optional: AppendDoc on hot paths,<br/>Margin where it reads better"]
```

### 1️⃣ Rewrite the imports

| Before | After |
| --- | --- |
| `"github.com/MakeNowJust/heredoc/v2"` | `"github.com/slashdevops/heredoc"` |
| `. "github.com/MakeNowJust/heredoc/v2/dot"` | `. "github.com/slashdevops/heredoc/dot"` |

The package is still named `heredoc`, so calls (`heredoc.Doc`,
`heredoc.Docf`) do not change. The dot package was named `heredoc_dot` and is
now `dot`; with a dot import the name does not appear in the code.

```bash
# Linux (GNU sed)
grep -rl 'github.com/MakeNowJust/heredoc/v2' --include='*.go' . \
  | xargs sed -i 's#github.com/MakeNowJust/heredoc/v2#github.com/slashdevops/heredoc#g'

# macOS (BSD sed)
grep -rl 'github.com/MakeNowJust/heredoc/v2' --include='*.go' . \
  | xargs sed -i '' 's#github.com/MakeNowJust/heredoc/v2#github.com/slashdevops/heredoc#g'
```

A named import of the dot package, such as
`hd "github.com/MakeNowJust/heredoc/v2/dot"`, keeps working: only its path
changes.

### 2️⃣ Update the module requirements

```bash
go get github.com/slashdevops/heredoc@latest
go mod tidy   # removes github.com/MakeNowJust/heredoc/v2 when nothing imports it
```

Your module needs `go 1.27` or newer in its `go.mod`.

### 3️⃣ Check

```bash
go build ./...
go test ./...
```

The output of `Doc` and `Docf` is identical, so tests that compared against
it keep passing.

### 4️⃣ Optional improvements

| | Where | Change |
| --- | --- | --- |
| 🧱 | A loop or handler that renders text into a buffer | `buf = heredoc.AppendDoc(buf[:0], raw)`, no allocation |
| 📐 | Text whose every line must start with spaces | `heredoc.Margin` with a `\|` margin |
| 🧊 | `heredoc.Doc` of a constant called per request | Move it into a package-level `var` |

## 🧵 From strings.TrimSpace and hand-written helpers

A common hand-written approach:

```go
strings.TrimSpace(`
	Usage: tool
	  -v  verbose
`)
// "Usage: tool\n\t  -v  verbose": only the ends are trimmed
```

`strings.TrimSpace` removes the indentation of the first line only, and the
trailing newline. Replace it with `heredoc.Doc`, and add `strings.TrimSpace`
around it only if you relied on the missing final newline, or use
`heredoc.Margin`, which drops a blank last line.

Helpers built on `strings.Split`, a loop and `strings.Join` usually behave
like `Doc` for ordinary text; compare them on your inputs before replacing
them, especially for blank lines and tabs.

## 🐍 From dedent-style libraries

Libraries modelled on Python's `textwrap.dedent` remove the longest common
whitespace **prefix**, and turn whitespace-only lines into empty lines.
`heredoc.Doc` compares indentation by **length**, and treats the first line
and the last line specially (see
[how-it-works.md](how-it-works.md#-doc-the-rules)). For text indented with
one kind of whitespace and with no blank lines holding spaces, the results
are the same once the leading newline is accounted for.
