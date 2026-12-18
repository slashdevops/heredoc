# 📜 heredoc

[![Go Reference](https://pkg.go.dev/badge/github.com/slashdevops/heredoc.svg)](https://pkg.go.dev/github.com/slashdevops/heredoc)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/slashdevops/heredoc?style=plastic)
[![license](https://img.shields.io/github/license/slashdevops/heredoc.svg)](https://github.com/slashdevops/heredoc/blob/main/LICENSE)
[![Main](https://github.com/slashdevops/heredoc/actions/workflows/main.yaml/badge.svg)](https://github.com/slashdevops/heredoc/actions/workflows/main.yaml)
[![Release](https://github.com/slashdevops/heredoc/actions/workflows/release.yml/badge.svg)](https://github.com/slashdevops/heredoc/actions/workflows/release.yml)
[![release](https://img.shields.io/github/release/slashdevops/heredoc/all.svg)](https://github.com/slashdevops/heredoc/releases)
[![CodeQL Advanced](https://github.com/slashdevops/heredoc/actions/workflows/codeql.yml/badge.svg)](https://github.com/slashdevops/heredoc/actions/workflows/codeql.yml)

**Here-documents for Go: write multi-line text indented with your code, and
get it back without the indentation. Fast, allocation-lean, and byte-for-byte
compatible with
[github.com/MakeNowJust/heredoc](https://github.com/MakeNowJust/heredoc).**

> 💡 Inspired by
> [github.com/MakeNowJust/heredoc](https://github.com/MakeNowJust/heredoc) by
> TSUYUSATO Kitsune. `heredoc.Doc` returns exactly what that package's v2
> returns, for every input, so switching is a change of import path. A fuzz
> test checks that on every pull request.

```go
fmt.Print(heredoc.Doc(`
    Usage: tool [flags] <file>

    Flags:
      -o string  output file
      -v         verbose
`))
```

```text
Usage: tool [flags] <file>

Flags:
  -o string  output file
  -v         verbose
```

✅ Standard library only · ✅ Go 1.27+ · ✅ Drop-in for `MakeNowJust/heredoc/v2` ·
✅ 0 allocations when nothing is indented · ✅ 1 exactly-sized allocation otherwise ·
✅ Safe for concurrent use

---

## 📖 Table of contents

- [🤔 Why](#-why)
- [📦 Install and update](#-install-and-update)
- [🚀 Quick start](#-quick-start)
- [🧰 API](#-api)
- [📏 The rules](#-the-rules)
- [🔁 Migrating from MakeNowJust/heredoc](#-migrating-from-makenowjustheredoc)
- [⚡ Performance](#-performance)
- [🌍 Compatibility](#-compatibility)
- [📚 Documentation](#-documentation)
- [🤝 Contributing and security](#-contributing-and-security)
- [🙏 Acknowledgements](#-acknowledgements)
- [📄 License](#-license)

## 🤔 Why

A Go raw string literal keeps every byte between its backquotes, the
indentation of the surrounding code included:

```go
func usage() string {
	return `
		Usage: tool [flags]
	`
}
// usage() == "\n\t\tUsage: tool [flags]\n\t"
```

Without help you either break the indentation of your code, or ship the
indentation in your output. A *here-document*, the multi-line string of
shells, Ruby, PHP, Perl, Kotlin, Java and C#, removes what the code added and
keeps what the text meant. `heredoc` brings that to Go, with no dependency and
with as little work as it can do.

## 📦 Install and update

### ✅ Requirements

| | Requirement |
| --- | --- |
| 🐹 | Go **1.27** or newer (`go version`) |
| 📦 | A module (`go mod init` if your project has no `go.mod` yet) |
| 🚫 | Nothing else: `heredoc` uses the standard library only, tests included |

### ⬇️ Install

```bash
go get github.com/slashdevops/heredoc@latest
```

Then import it:

```go
import "github.com/slashdevops/heredoc"
```

`go get` adds the requirement to your `go.mod`; `go build` and `go test`
download it on a fresh checkout, and `go mod tidy` keeps the requirement only
while something imports the package.

### ⬆️ Update

```bash
# 🔎 see the version you use, and whether a newer one exists
go list -m -u github.com/slashdevops/heredoc

# 📜 list every published version
go list -m -versions github.com/slashdevops/heredoc

# ⬆️ update to the latest release
go get -u github.com/slashdevops/heredoc@latest

# 🩹 update to the latest patch of the minor version you use
go get -u=patch github.com/slashdevops/heredoc

# 📌 use one exact version (see the releases page for the tags)
go get github.com/slashdevops/heredoc@<version>

# 🧹 tidy go.mod and go.sum afterwards
go mod tidy
```

Releases and their notes are on the
[releases page](https://github.com/slashdevops/heredoc/releases). Until the
first tag is published, `@latest` resolves to the newest commit of `main`.

### 🤖 Keep it updated automatically

With [Dependabot](https://docs.github.com/en/code-security/dependabot), add to
`.github/dependabot.yml`:

```yaml
version: 2
updates:
  - package-ecosystem: "gomod"
    directory: "/"
    schedule:
      interval: "weekly"
```

[Renovate](https://docs.renovatebot.com/modules/manager/gomod/) picks up
`go.mod` with no configuration.

### 🗄️ Vendoring, proxies and air-gapped builds

```bash
go mod vendor                         # 📁 copy it into ./vendor
GOPROXY=https://proxy.golang.org go get github.com/slashdevops/heredoc@latest   # 🌐 explicit public proxy
GOFLAGS=-mod=mod go build ./...       # 🔧 build from the module cache, ignoring ./vendor
```

The module is public and its checksum is in the public checksum database, so
no `GOPRIVATE` or `GONOSUMDB` setting is needed.

### 🗑️ Remove

Delete the imports, then `go mod tidy`.

## 🚀 Quick start

```go
package main

import (
	"fmt"
	"os"

	"github.com/slashdevops/heredoc"
)

func main() {
	// 1️⃣ Doc: remove the indentation the code added.
	fmt.Print(heredoc.Doc(`
		Usage: tool [flags] <file>

		Flags:
		  -v  verbose
	`))

	// 2️⃣ Docf: the same, then fmt.Sprintf.
	fmt.Print(heredoc.Docf(`
		Hello, %s!
		You have %d new messages.
	`, "gopher", 3))

	// 3️⃣ AppendDoc: write into a buffer you own, with no allocation.
	buf := make([]byte, 0, 256)
	buf = heredoc.AppendDoc(buf, `
		# generated file, do not edit
	`)
	os.Stdout.Write(buf)

	// 4️⃣ Margin: mark the margin with "|", and keep every leading space.
	fmt.Println(heredoc.Margin(`
		|  SELECT id, name
		|    FROM users
		|   WHERE id = $1
	`))
}
```

More runnable examples are on
[pkg.go.dev](https://pkg.go.dev/github.com/slashdevops/heredoc#pkg-examples)
and in [example_test.go](example_test.go).

## 🧰 API

| | Function | Returns | Allocations |
| --- | --- | --- | --- |
| 📜 | `Doc(raw string) string` | `raw` without its common indentation | 0 when nothing is removed, else 1 |
| 🧾 | `Docf(raw string, args ...any) string` | `fmt.Sprintf(Doc(raw), args...)` | as `Doc`, plus `fmt` |
| 🧱 | `AppendDoc(dst []byte, raw string) []byte` | `dst` with `Doc(raw)` appended | 0 when `dst` has the capacity |
| 📐 | `Margin(raw string) string` | `raw` without the margin each line marks with `\|` | 0 when nothing is removed, else 1 |
| 🧾 | `Marginf(raw string, args ...any) string` | `fmt.Sprintf(Margin(raw), args...)` | as `Margin`, plus `fmt` |
| 🔧 | `MarginPrefix(raw, prefix string) string` | `Margin` with your own prefix | as `Margin` |

And for a dot import, package
[`github.com/slashdevops/heredoc/dot`](dot/dot.go): `D` (`Doc`), `Df`
(`Docf`), `M` (`Margin`) and `Mf` (`Marginf`).

```mermaid
flowchart LR
    RAW["📝 raw string literal"] --> Q{"🤔 what do you need?"}
    Q -- "indentation inferred" --> DOC["📜 Doc / Docf"]
    Q -- "into your own buffer" --> APP["🧱 AppendDoc"]
    Q -- "every line keeps its leading spaces" --> MAR["📐 Margin / Marginf / MarginPrefix"]
    DOC --> OUT["✅ text"]
    APP --> OUT
    MAR --> OUT
```

## 📏 The rules

`Doc` follows the rules of
[github.com/MakeNowJust/heredoc/v2](https://github.com/MakeNowJust/heredoc),
quirks included:

| | Rule | Example (quoted with `%q`) |
| --- | --- | --- |
| 1️⃣ | A leading newline is dropped. Without one, the **first line is kept as written** and not measured. | `"Foo\n\t\tBar"` → `"Foo\nBar"` |
| 2️⃣ | **Indentation is spaces and tabs**, one each. Anything else (U+3000, NBSP, `\r`) is content. | `"\n\t  a\n    b"` → `"a\n b"` |
| 3️⃣ | The indentation removed is the **smallest of the lines with content**. Blank lines do not count. | `"\n    a\n  b"` → `"  a\nb"` |
| 4️⃣ | A blank line **long enough loses it**; a **shorter one is kept** as it is. | `"\n    a\n  \n    b"` → `"a\n  \nb"` |
| 5️⃣ | A blank **last line shorter** than the indentation **becomes empty**: the closing backquote's indentation never leaks. | `"\n    a\n  "` → `"a\n"` |
| 6️⃣ | With **no line of content**, only rule 5 applies. | `"\n   \n  "` → `"   \n"` |

```mermaid
flowchart TD
    A["📝 raw"] --> B{"starts with a newline?"}
    B -- yes --> C["drop it; every line is measured"]
    B -- no --> D["keep line 1 as written; measure the rest"]
    C --> E["🔎 indent = smallest indentation<br/>of the lines with content"]
    D --> E
    E --> F{"a line"}
    F -- "content" --> G["✂️ remove indent bytes"]
    F -- "blank, long enough" --> G
    F -- "blank, shorter, not last" --> H["📌 keep unchanged"]
    F -- "blank, shorter, last" --> I["🧹 drop"]
```

`Margin` follows Kotlin's
[`trimMargin`](https://kotlinlang.org/api/core/kotlin-stdlib/kotlin.text/trim-margin.html):
every line loses its leading spaces and tabs followed by `|`, lines without
the prefix are kept, and a blank first or last line is dropped.

The full specification, with the reasoning and many examples, is in
[docs/how-it-works.md](docs/how-it-works.md).

## 🔁 Migrating from MakeNowJust/heredoc

`Doc`, `Docf` and the dot package's `D` and `Df` return what
`github.com/MakeNowJust/heredoc/v2` returns, byte for byte. The package name
is the same (`heredoc`), so only the import path changes:

```bash
# 🔁 rewrite the import paths (GNU sed; on macOS use sed -i '')
grep -rl 'github.com/MakeNowJust/heredoc/v2' --include='*.go' . \
  | xargs sed -i 's#github.com/MakeNowJust/heredoc/v2#github.com/slashdevops/heredoc#g'

# 📦 fetch the new module, drop the old one
go get github.com/slashdevops/heredoc@latest
go mod tidy

# ✅ prove nothing changed
go test ./...
```

| `github.com/MakeNowJust/heredoc/v2` | `github.com/slashdevops/heredoc` |
| --- | --- |
| `heredoc.Doc` | `heredoc.Doc` ✅ identical output |
| `heredoc.Docf` | `heredoc.Docf` ✅ identical output |
| `heredoc_dot.D` (`.../v2/dot`) | `dot.D` (`.../heredoc/dot`) ✅ identical output |
| `heredoc_dot.Df` (`.../v2/dot`) | `dot.Df` (`.../heredoc/dot`) ✅ identical output |
| | ➕ `AppendDoc`, `Margin`, `Marginf`, `MarginPrefix`, `dot.M`, `dot.Mf` |

Step by step, and for other libraries: [docs/migration.md](docs/migration.md).

## ⚡ Performance

Apple M5 Pro, macOS 27, Go 1.27.5,
`go test -run '^$' -bench . -benchmem -count 6` (medians). MakeNowJust is
`github.com/MakeNowJust/heredoc/v2`'s implementation, run by the same
benchmark:

| Input | `heredoc.Doc` | MakeNowJust | Speed-up | Allocations |
| --- | ---: | ---: | ---: | ---: |
| 🟢 small, 7 lines, 91 B | 63.7 ns | 97.6 ns | **1.5×** | **1** vs 2 |
| 🟢 medium, 62 lines, 2.1 KiB | 717 ns | 1 097 ns | **1.5×** | **1** vs 2 |
| 🟢 large, 1 922 lines, 67 KiB | 32.2 µs | 34.4 µs | **1.07×** | **1** vs 2 |
| 🟢 flat, nothing to remove, 1.1 KiB | 11.3 ns | 410.8 ns | **36×** | **0** vs 2 |
| 🟢 first line kept, 4 lines | 40.8 ns | 59.6 ns | **1.5×** | **1** vs 2 |
| 🧱 `AppendDoc`, small, reused buffer | 52.3 ns | — | | **0** |

Bytes allocated are 31–50% lower: the result is allocated once, at its exact
size, with no intermediate `[]string`.

```mermaid
xychart-beta
    title "ns/op, lower is better: bars MakeNowJust/heredoc/v2, line heredoc"
    x-axis ["small", "first-line", "flat", "medium"]
    y-axis "ns/op" 0 --> 1200
    bar [97.6, 59.6, 410.8, 1097]
    line [63.7, 40.8, 11.3, 717]
```

Methodology and every benchmark: [docs/performance.md](docs/performance.md).

## 🌍 Compatibility

| | |
| --- | --- |
| 🔁 **Behaviour** | `Doc`/`Docf` equal `github.com/MakeNowJust/heredoc/v2` for every input: table tests, a 5 000-document randomized test, and a fuzz target run in CI |
| 🐹 **Go** | 1.27 and newer |
| 🖥️ **Tested on** | Linux, macOS and Windows (with `-race`), and linux/386 (32-bit) |
| 🌍 **Builds on** | every `GOOS`/`GOARCH` Go supports: pure Go, no cgo, no build tags, no assembly, checked in CI for 18 platforms including big-endian s390x and WebAssembly |
| 🧵 **Concurrency** | Every function is pure and safe for concurrent use |
| 🔤 **Text** | Bytes in, bytes out: invalid UTF-8 passes through, and only ASCII spaces and tabs are ever removed, so valid UTF-8 stays valid |

How it compares with here-documents in other languages:
[docs/compatibility.md](docs/compatibility.md).

## 📚 Documentation

| | Document | What's in it |
| --- | --- | --- |
| 🗺️ | [docs/README.md](docs/README.md) | Index and reading order |
| 🏗️ | [docs/architecture.md](docs/architecture.md) | Package layout, API surface, data flow and design decisions |
| ⚙️ | [docs/how-it-works.md](docs/how-it-works.md) | The rules, the two-pass algorithm, exact sizing, worked examples |
| 🧑‍💻 | [docs/usage.md](docs/usage.md) | Recipes: CLI help, SQL, templates, code generation, tests, buffers |
| 🌍 | [docs/compatibility.md](docs/compatibility.md) | MakeNowJust parity, platforms, other languages' here-documents |
| 🔁 | [docs/migration.md](docs/migration.md) | Moving from MakeNowJust/heredoc and other approaches |
| ⚡ | [docs/performance.md](docs/performance.md) | Benchmarks, charts and how to read them |
| 📘 | [pkg.go.dev](https://pkg.go.dev/github.com/slashdevops/heredoc) | API reference and runnable examples |

## 🤝 Contributing and security

- 🛠️ Contributions are welcome: read [CONTRIBUTING.md](CONTRIBUTING.md). Every
  commit is signed off under the [DCO](DCO.md) (`git commit -s`).
- 🔒 Found an input that makes the library panic, hang or use unbounded
  memory? **Report it privately**, as [SECURITY.md](SECURITY.md) explains.
- 🤝 [Code of Conduct](CODE_OF_CONDUCT.md).

## 🙏 Acknowledgements

- 💡 [github.com/MakeNowJust/heredoc](https://github.com/MakeNowJust/heredoc)
  by TSUYUSATO Kitsune, MIT licensed, which this package is inspired by and
  compatible with. Its implementation is kept in
  [reference_test.go](reference_test.go), with its license, as the oracle the
  tests and the fuzz target compare against.
- 📐 Kotlin's
  [`trimMargin`](https://kotlinlang.org/api/core/kotlin-stdlib/kotlin.text/trim-margin.html),
  which `Margin` is modelled on.

## 📄 License

[Apache License 2.0](LICENSE)
