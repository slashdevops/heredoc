# ⚙️ How it works

This page specifies exactly what `Doc` and `Margin` return, then shows how
`Doc` computes it in two passes and one allocation.

## 📜 `Doc`: the rules

`Doc` returns what
[github.com/MakeNowJust/heredoc/v2](https://github.com/MakeNowJust/heredoc)
returns. Its behaviour, stated as rules:

### 1️⃣ The first line

- When `raw` starts with `\n`, that newline is dropped, and **every** line is
  measured and dedented.
- Otherwise the first line is the **head**: it is kept exactly as written, and
  it takes no part in measuring. Only the lines after it, the **body**, are
  dedented.

```go
heredoc.Doc("Foo\n\t\tBar")   // "Foo\nBar"  — Foo is the head
heredoc.Doc("  a\n  b")       // "  a\nb"    — the head keeps its spaces
heredoc.Doc("Foo Bar")        // "Foo Bar"   — no newline: the head is all
```

### 2️⃣ Indentation

The indentation of a line is its run of leading **spaces (U+0020) and tabs
(U+0009)**, each counting as **one**. A tab is not expanded to a tab stop.
Every other character, including U+3000 IDEOGRAPHIC SPACE, U+00A0 NO-BREAK
SPACE and `\r`, is content.

A line is **blank** when it holds only spaces and tabs (or nothing). A line
with any other byte has **content**.

### 3️⃣ The indentation removed

The indentation removed, `indent`, is the **smallest indentation of the body's
lines with content**. Blank lines do not count. Because each space or tab
counts as one, mixed indentation is compared by length:

```go
heredoc.Doc("\n\t  a\n    b")   // "a\n b" — indent 3: "\t  " and "   " are removed
```

Only spaces and tabs are ever removed: a line with content is indented at
least `indent`, and a blank line is cut only when it is at least that long.

### 4️⃣ Each line of the body

| Line | Result |
| --- | --- |
| Content | Its first `indent` bytes are removed |
| Blank, at least `indent` long | Its first `indent` bytes are removed; the rest stays |
| Blank, shorter, **not** the last line | Kept unchanged |
| Blank, shorter, the **last** line | Dropped: it becomes empty |

The last-line rule is what keeps the indentation of the closing backquote out
of the result, and what makes a heredoc end with exactly one newline:

```go
heredoc.Doc(`
		Foo
	`)   // "Foo\n": the last line, "\t", is shorter than 2, and is dropped
```

### 5️⃣ No line with content

When no line of the body has content, nothing is removed from any line but
the last, which is dropped:

```go
heredoc.Doc("\n   \n  ")   // "   \n"
heredoc.Doc("\n")          // ""
```

### 🗺️ The rules as a state machine

```mermaid
stateDiagram-v2
    [*] --> Start
    Start --> Body: raw starts with a newline (drop it)
    Start --> Head: otherwise
    Head --> Done: no newline (result = raw)
    Head --> Body: keep line 1 and its newline
    Body --> Measure: every line
    Measure --> Content: has a byte other than space or tab
    Measure --> Blank: only spaces and tabs
    Content --> Measure: indent = min(indent, its indentation)
    Blank --> Measure: counted by length
    Measure --> Decide: last line read
    Decide --> Done: indent is 0 (result = substring)
    Decide --> Done: no content (result = substring without the last line)
    Decide --> Render: otherwise
    Render --> Done: one allocation of exactly size bytes
```

## ⚙️ `Doc`: the algorithm

### 🔎 Pass 1: `scan`

`scan` walks the body line by line, finding each newline with
`strings.IndexByte`, which is vectorised on every major architecture. For each
line it counts the leading spaces and tabs, then:

- **content** with indentation 0: stops at once. Nothing is removed from any
  line, so the result is a substring of `raw`, returned with no allocation;
- **content** otherwise: counts the line, and lowers `indent` if needed;
- **blank**: counts it in a bucket by its length, 0 to 31, or 32-and-over.

It also writes the offsets of the first 64 newlines into a small array on the
caller's stack.

### 📏 Exact size, in the same pass

The result's length depends on `indent`, known only at the end of the scan.
It is computed from what the scan counted:

```text
size = len(head) + len(body)
     − indent × (lines with content)
     − indent × (blank lines, not last, at least indent long)
     − (last line blank ? min(len(last), indent) : 0)
```

The middle term is the sum of the buckets from `indent` up. When `indent` is
32 or more, the last bucket mixes lengths, so blank lines are measured again,
which only happens with very deep indentation.

```mermaid
flowchart LR
    subgraph scan["🔎 scan: one pass"]
        L["each line"] --> K{"kind?"}
        K -- "content" --> C["content++<br/>indent = min(indent, n)"]
        K -- "blank" --> BL["blanks[min(len, 32)]++"]
        L --> E["first 64 line ends<br/>→ stack array"]
    end
    C --> SZ["size = len − indent × content<br/>− indent × Σ blanks[indent:]<br/>− last-line term"]
    BL --> SZ
    SZ --> A["make([]byte, size)"]
```

### ✂️ Pass 2: `render`

`render` copies the head, then each line of the body without its first
`indent` bytes. A line and its newline are copied in one `copy`. The first 64
lines come from the remembered offsets, with no search; after them, `render`
searches for newlines again.

```mermaid
flowchart TD
    R0["copy head"] --> R1{"recorded line end?"}
    R1 -- "yes (first 64 lines)" --> R2["line = body[from : end+1]"]
    R1 -- "no" --> R3["IndexByte(body, newline)"]
    R3 -- "found" --> R2
    R3 -- "last line" --> R5{"len ≥ indent?"}
    R2 --> R4["copy line[indent:], or the whole<br/>line when it is shorter"]
    R4 --> R1
    R5 -- "yes" --> R6["copy last[indent:]"]
    R5 -- "no" --> R7["drop it"]
```

The buffer is exactly `size` bytes; `Doc` returns it as a string without
copying it (`unsafe.String`, as `strings.Builder` does), and `AppendDoc`
writes into the caller's slice instead.

### 🧮 A worked example

```go
raw := "\n\t\tUsage:\n\n\t\t  -v\n\t"
```

| Line | Bytes | Kind | Indentation | Output |
| --- | --- | --- | --- | --- |
| 1 | `\t\tUsage:` | content | 2 | `Usage:` |
| 2 | *(empty)* | blank, 0 | — | *(empty, kept)* |
| 3 | `\t\t  -v` | content | 4 | `  -v` |
| 4 | `\t` | blank, last, 1 < 2 | — | dropped |

`indent` = 2, size = 0 + 18 − 2 × 2 − 0 − 1 = 13, and the result is
`"Usage:\n\n  -v\n"`, 13 bytes.

## 📐 `Margin`: the rules

`Margin` is modelled on Kotlin's
[`trimMargin`](https://kotlinlang.org/api/core/kotlin-stdlib/kotlin.text/trim-margin.html).
Where `Doc` infers what to remove, `Margin` reads it from a marker, so the
text can keep leading spaces on every line, and an editor that re-indents the
code cannot change the result.

1. If the first line is blank, it is dropped with its newline. If the last
   line is blank, it is dropped with the newline before it.
2. In every remaining line, leading spaces and tabs followed by the prefix
   (`|` for `Margin`) are removed.
3. A line where the prefix does not follow the leading spaces and tabs is
   kept unchanged.

```mermaid
flowchart LR
    I["📝 raw"] --> T["drop a blank first line<br/>and a blank last line"]
    T --> L{"each line:<br/>spaces/tabs then prefix?"}
    L -- "yes" --> X["✂️ remove both"]
    L -- "no" --> K["📌 keep the line"]
    X --> O["✅ joined with newlines"]
    K --> O
```

```go
heredoc.Margin(`
    |  SELECT id
    |    FROM users
`)   // "  SELECT id\n    FROM users"

heredoc.MarginPrefix(`
    >| a | b |
`, ">")   // "| a | b |"
```

`Margin` counts the bytes the margins take in a first pass, then copies each
line without its margin into one allocation of exactly the result's size. A
text with no margin is returned as a substring, with no allocation. An empty
prefix removes the leading spaces and tabs of every line.

Differences from Kotlin, which follow from Go's strings being bytes: only
spaces and tabs are whitespace, only `\n` ends a line (`\r` is content), and
an empty prefix is allowed.
