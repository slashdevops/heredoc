# ⚡ Performance

`Doc` is called on string literals, often at start-up, sometimes per request.
The goals: no allocation when nothing is removed, a single allocation of
exactly the result's size otherwise, and fewer passes over the text than a
split-and-join implementation makes.

## 📊 Results

Apple M5 Pro, macOS 27, Go 1.27.5,
`go test -run '^$' -bench . -benchmem -count 6`, medians. **MakeNowJust** is
the implementation of `github.com/MakeNowJust/heredoc/v2`, kept in
[reference_test.go](../reference_test.go) and run by the same benchmark, on
the same inputs, in the same process.

### 📜 `Doc` against MakeNowJust/heredoc/v2

| Input | Size | `heredoc.Doc` | MakeNowJust | Speed-up | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 🟢 `small`: usage text | 7 lines, 91 B | 63.7 ns | 97.6 ns | **1.53×** | **96** vs 192 | **1** vs 2 |
| 🟢 `first-line`: first line kept | 4 lines, 85 B | 40.8 ns | 59.6 ns | **1.46×** | **80** vs 144 | **1** vs 2 |
| 🟢 `medium`: 62 lines | 2.1 KiB | 717 ns | 1 097 ns | **1.53×** | **2 304** vs 3 328 | **1** vs 2 |
| 🟢 `large`: 1 922 lines | 67 KiB | 32.2 µs | 34.4 µs | **1.07×** | **73 728** vs 106 496 | **1** vs 2 |
| 🟢 `flat`: nothing to remove | 22 lines, 1.1 KiB | 11.3 ns | 410.8 ns | **36×** | **0** vs 1 504 | **0** vs 2 |

### 🧱 The other functions

| Benchmark | ns/op | Throughput | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| 🟢 `AppendDoc/small`, reused buffer | 52.3 | 1.7 GB/s | 0 | 0 |
| 🟢 `AppendDoc/first-line`, reused buffer | 33.3 | 2.6 GB/s | 0 | 0 |
| 🟢 `AppendDoc/medium`, reused buffer | 576.8 | 3.7 GB/s | 0 | 0 |
| 🟢 `AppendDoc/large`, reused buffer | 29 618 | 2.3 GB/s | 0 | 0 |
| 🟢 `AppendDoc/flat`, reused buffer | 23.6 | 49 GB/s | 0 | 0 |
| 🟢 `Docf`, two arguments | 79.1 | | 56 | 2 |
| 🟢 `Margin/small` | 52.9 | 1.2 GB/s | 64 | 1 |
| 🟢 `Margin/large`, 2 000 lines | 37 802 | 3.4 GB/s | 122 881 | 1 |
| 🟢 `Margin/no-margin` | 150.4 | 7.4 GB/s | 0 | 0 |
| 🟢 `DocParallel` (15 goroutines) | 26.8 | 3.4 GB/s | 96 | 1 |

## 🔍 Reading the numbers

```mermaid
xychart-beta
    title "ns/op, lower is better: bars MakeNowJust/heredoc/v2, line heredoc"
    x-axis ["small", "first-line", "flat", "medium"]
    y-axis "ns/op" 0 --> 1200
    bar [97.6, 59.6, 410.8, 1097]
    line [63.7, 40.8, 11.3, 717]
```

```mermaid
xychart-beta
    title "Bytes allocated per call (B/op): bars MakeNowJust, line heredoc"
    x-axis ["small", "first-line", "flat", "medium"]
    y-axis "B/op" 0 --> 3500
    bar [192, 144, 1504, 3328]
    line [96, 80, 0, 2304]
```

- **One allocation, not two.** MakeNowJust allocates the `[]string` of lines
  and then the joined result. `Doc` allocates the result only, at its exact
  size, so it allocates 31–50% fewer bytes, and the memory a long-lived
  result keeps is exactly its length.
- **Nothing to remove costs nothing.** When a line with content has no
  indentation, the scan stops there and `Doc` returns a substring of its
  input: `flat` is 36× faster, with no allocation.
- **Fewer passes for typical documents.** Finding newlines is most of the
  work. The scan remembers where the first 64 lines end, so `render` does not
  search for them again: `small` and `medium` are about 1.5× faster.
- **Long documents** (beyond 64 lines) search for line ends twice, as the
  reference effectively does; the single exact allocation still makes them
  faster and 31% lighter.
- **`AppendDoc`** with a buffer that has room allocates nothing: a
  pre-allocated or pooled buffer makes rendering free of garbage.
- **No shared state.** Calls share nothing, so `DocParallel` scales with
  cores.

## 🧠 Where the time goes

```mermaid
flowchart LR
    subgraph mnj["MakeNowJust/heredoc/v2"]
        M1["strings.Split<br/>count + search + slice alloc"] --> M2["measure each line"] --> M3["slice each line"] --> M4["strings.Join<br/>result alloc + copy"]
    end
    subgraph hd["heredoc.Doc"]
        H1["scan<br/>search + measure + count,<br/>remember 64 line ends"] --> H2["one exact alloc"] --> H3["render<br/>copy each line"]
    end
```

## 🧪 Running them

```bash
# everything
go test -run '^$' -bench . -benchmem ./...

# Doc against MakeNowJust only
go test -run '^$' -bench 'BenchmarkDoc$' -benchmem

# compare a change: run before and after, then
go install golang.org/x/perf/cmd/benchstat@latest
go test -run '^$' -bench . -benchmem -count 10 > old.txt   # on main
go test -run '^$' -bench . -benchmem -count 10 > new.txt   # on your branch
benchstat old.txt new.txt
```

`benchstat` is a tool you run, not a dependency of the module.

The allocation counts are not only measured but enforced:
`TestDocAllocations`, `TestAppendDocDoesNotAllocateWithCapacity` and
`TestMarginAllocations` fail if a change adds an allocation.
