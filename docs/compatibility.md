# 🌍 Compatibility

Compatibility comes first in `heredoc`, together with performance. This page
says what it is compatible with, how that is checked, and how it relates to
here-documents in other languages.

## 🔁 With github.com/MakeNowJust/heredoc

`heredoc` is inspired by
[github.com/MakeNowJust/heredoc](https://github.com/MakeNowJust/heredoc), the
long-standing here-document package for Go. **`Doc` and `Docf` return byte
for byte what its v2 returns, for every input**, and so do `dot.D` and
`dot.Df`.

### 🧪 How it is checked

```mermaid
flowchart LR
    REF["📚 reference_test.go<br/>MakeNowJust/heredoc/v2's Doc,<br/>kept with its MIT license"]
    subgraph checks["🧪 checks"]
        T["📋 table: every rule and quirk,<br/>each expectation also checked<br/>against the reference"]
        R["🎲 5 000 random documents:<br/>up to 150 lines, indentation up to 50,<br/>tabs, spaces, CR, U+3000"]
        F["🐛 FuzzDoc: Doc and AppendDoc<br/>vs the reference, 60 s per PR"]
    end
    REF --> T & R & F
    T & R & F --> V["✅ identical output"]
```

The reference is that package's own code, not a re-statement of it, so the
oracle cannot drift from what users of that package get.

### 🧷 Behaviours that are kept on purpose

A rewrite that "fixes" any of these would change output for someone. They
are kept, and pinned by tests:

| | Behaviour | Example (`%q`) |
| --- | --- | --- |
| 1️⃣ | A first line not preceded by a newline is kept and not measured | `"  a\n  b"` → `"  a\nb"` |
| 2️⃣ | Tabs and spaces count one each; a tab is not a tab stop | `"\n\t  a\n    b"` → `"a\n b"` |
| 3️⃣ | `\r` is content: a CRLF blank line has indentation 0 | `"\n  a\n\r\n  b"` → `"  a\n\r\n  b"` |
| 4️⃣ | U+3000 and U+00A0 are content | `"\n　x"` → `"　x"` |
| 5️⃣ | A blank line shorter than the indentation is kept unchanged, unless it is the last | `"\n    a\n  \n    b"` → `"a\n  \nb"` |
| 6️⃣ | A blank last line longer than the indentation keeps the excess | `"\n    a\n      "` → `"a\n  "` |
| 7️⃣ | With no line of content, only the last line changes | `"\n   \n  "` → `"   \n"` |

The behaviour of v1 (`github.com/MakeNowJust/heredoc` without `/v2`) was not
compared; check a v1 migration with your own tests.

### ➕ What is added

Additions never change `Doc`; they are new functions:

| | Addition | Why |
| --- | --- | --- |
| 🧱 | `AppendDoc` | Write into a reused buffer, with no allocation |
| 📐 | `Margin`, `Marginf`, `MarginPrefix` | Text whose every line starts with spaces, or that an editor re-indents |
| 🔹 | `dot.M`, `dot.Mf` | `Margin` for a dot import |

## 🪶 With your dependency graph

`heredoc` has **zero external dependencies**, so it is compatible with any
dependency graph: adding it adds one module and no transitive requirement,
and cannot conflict with the versions your other dependencies need.

```text
$ go list -m all          # in this repository
github.com/slashdevops/heredoc
```

The comparison with MakeNowJust/heredoc does not import it either: its code
is copied into `reference_test.go`.

## 🐹 Go versions

| Go | Status |
| --- | --- |
| 1.27 and newer | ✅ supported, tested in CI with the version in `go.mod` |
| older | ❌ `go.mod` requires 1.27 |

The package's code, tests aside, uses nothing newer than Go 1.21 (`min`,
`slices.Grow`, `unsafe.String`); the requirement is the project's choice, so that it is
built and tested on supported Go releases only.

## 🖥️ Platforms

The package is pure Go: no cgo, no assembly, no build tags, no `syscall`.

| | Platform | In CI |
| --- | --- | --- |
| 🐧 | linux/amd64 | ✅ tests with `-race`, lint, coverage, fuzzing |
| 🍎 | darwin/arm64 (macOS) | ✅ tests with `-race` |
| 🪟 | windows/amd64 | ✅ tests with `-race` |
| 🧮 | linux/386 (32-bit `int`) | ✅ tests |
| 🌍 | linux/arm64, arm, riscv64, ppc64le, s390x (big-endian), mips64le, loong64; darwin/amd64; windows/arm64; freebsd, openbsd, netbsd; js/wasm; wasip1/wasm | ✅ `go vet`, tests included |

`.gitattributes` keeps every file LF on Windows checkouts, and Go removes
`\r` from raw string literals anyway, so the same source gives the same
result on every platform.

## 🌐 Here-documents in other languages

How the common indentation is decided differs between languages. `Doc`
follows MakeNowJust/heredoc, which infers it from the text like Ruby, Python
and Kotlin; `Margin` follows Kotlin's explicit margin.

| | Language | Syntax | Indentation removed | Blank lines | Tabs vs spaces |
| --- | --- | --- | --- | --- | --- |
| 🐹 | Go, `heredoc.Doc` | `heredoc.Doc(raw)` | Smallest indentation of lines with content | Do not count; short ones kept, a short last one dropped | One each |
| 🐹 | Go, `heredoc.Margin` | `heredoc.Margin(raw)` | Up to and including `\|` on each line | First and last dropped when blank | Both are leading blanks |
| 🐚 | POSIX shell | `<<-EOF` | Every leading **tab** | — | Spaces are never removed |
| 💎 | Ruby 2.3+ | `<<~EOS` | Smallest indentation of lines with content | Do not count | Tabs widened to tab stops for measuring |
| 🐍 | Python | `textwrap.dedent(s)` | Longest common leading-whitespace **prefix** | Do not count; normalised to empty | Must match exactly |
| ☕ | Java 15+ | `"""` text block | Smallest indentation, the closing `"""` line included | Do not count | One each; trailing spaces stripped |
| 🐘 | PHP 7.3+ | `<<<EOT` | The closing marker's indentation | — | Mixing them is a parse error |
| 🐪 | Perl 5.26+ | `<<~EOT` | The closing marker's indentation | — | Must match the marker |
| 🟣 | Kotlin | `trimIndent()` / `trimMargin()` | Smallest indentation / up to the margin prefix | First and last dropped when blank | Both are whitespace |
| #️⃣ | C# 11+ | `"""` raw string | The closing `"""` line's whitespace | — | Must match the closing line |
| 🕊️ | Swift | `"""` multi-line string | The closing `"""` line's whitespace | — | Must match the closing line |

```mermaid
flowchart TB
    Q{"how is the indentation decided?"}
    Q -- "inferred from the text" --> I["Go heredoc.Doc · Ruby squiggly heredoc<br/>Python dedent · Kotlin trimIndent · Java text block"]
    Q -- "by the closing delimiter" --> C["PHP · Perl · C# · Swift"]
    Q -- "marked on every line" --> M["Go heredoc.Margin · Kotlin trimMargin"]
    Q -- "fixed character" --> S["POSIX shell, tabs only"]
```

Go has no closing delimiter on its own line to measure (a raw string ends
wherever the backquote is), so inferring from the text, as `Doc` does, or
marking the margin, as `Margin` does, are the two approaches that fit.
