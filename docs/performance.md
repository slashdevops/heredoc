# ⚡ Performance

`Doc` is called on string literals, often at start-up, sometimes per request.
The goals: no allocation when nothing is removed, a single allocation of
exactly the result's size otherwise, and fewer passes over the text than a
split-and-join implementation makes.

## 📊 Results

Apple M5 Pro, macOS 27, Go 1.27.5,
`go test -run '^$' -bench . -benchmem -count 6 ./...`, medians. **MakeNowJust**
is the implementation of `github.com/MakeNowJust/heredoc/v2`, kept in
[reference_test.go](../reference_test.go) and run by the same benchmark, on
the same inputs, in the same process. Nothing is imported for it: the module
has zero external dependencies, benchmarks included.

### 📜 `Doc` against MakeNowJust/heredoc/v2 — `BenchmarkDoc`

| Input | Size | `heredoc.Doc` | MakeNowJust | Speed-up | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 🟢 `small`: usage text | 7 lines, 91 B | 58.9 ns | 91.4 ns | **1.55×** | **96** vs 192 | **1** vs 2 |
| 🟢 `first-line`: first line kept | 4 lines, 85 B | 37.6 ns | 55.1 ns | **1.46×** | **80** vs 144 | **1** vs 2 |
| 🟢 `medium`: 62 lines | 2.1 KiB | 684 ns | 1 056 ns | **1.54×** | **2 304** vs 3 328 | **1** vs 2 |
| 🟢 `large`: 1 922 lines | 67 KiB | 31.0 µs | 32.6 µs | **1.05×** | **73 728** vs 106 496 | **1** vs 2 |
| 🟢 `flat`: nothing to remove | 22 lines, 1.1 KiB | 10.5 ns | 390.9 ns | **37×** | **0** vs 1 504 | **0** vs 2 |

### 📈 Scaling with the number of lines — `BenchmarkDocScaling`

Each line is 44 bytes, indented with two tabs.

| Lines | `heredoc.Doc` | MakeNowJust | Speed-up | B/op | allocs/op |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 1 | 29.2 ns | 41.5 ns | **1.42×** | **48** vs 80 | **1** vs 2 |
| 10 | 126.6 ns | 205.2 ns | **1.62×** | **416** vs 592 | **1** vs 2 |
| 64 | 747 ns | 1 177 ns | **1.58×** | **2 688** vs 3 840 | **1** vs 2 |
| 100 | 1.32 µs | 1.89 µs | **1.43×** | **4 864** vs 6 656 | **1** vs 2 |
| 1 000 | 16.1 µs | 17.8 µs | **1.11×** | **49 152** vs 65 536 | **1** vs 2 |
| 10 000 | 161.7 µs | 180.3 µs | **1.12×** | **417 798** vs 581 636 | **1** vs 2 |

```mermaid
xychart-beta
    title "ns/op by lines, lower is better: bars MakeNowJust/heredoc/v2, line heredoc"
    x-axis ["1", "10", "64", "100", "1000"]
    y-axis "ns/op" 0 --> 18000
    bar [41.5, 205.2, 1177, 1892, 17842]
    line [29.2, 126.6, 747, 1322, 16108]
```

### ↹ Kinds of indentation — `BenchmarkDocIndentation`

25 lines, a third of them blank. `deep-40` is indented 40 spaces, past the
32 lengths the scan counts one by one, so blank lines are measured again.

| Indentation | `heredoc.Doc` | MakeNowJust | Speed-up | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: |
| 🟢 tabs (2) | 245.6 ns | 438.9 ns | **1.79×** | **448** vs 864 | **1** vs 2 |
| 🟢 spaces (8) | 250.8 ns | 492.1 ns | **1.96×** | **448** vs 864 | **1** vs 2 |
| 🟢 mixed (tab + 4 spaces) | 262.4 ns | 503.6 ns | **1.92×** | **448** vs 864 | **1** vs 2 |
| 🟠 deep, 40 spaces | 576.9 ns | 754.5 ns | **1.31×** | **448** vs 864 | **1** vs 2 |

### 🧱 The other functions

| Benchmark | ns/op | Throughput | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: |
| 🟢 `AppendDoc/small`, reused buffer | 49.5 | 1.8 GB/s | 0 | 0 |
| 🟢 `AppendDoc/first-line`, reused buffer | 32.2 | 2.6 GB/s | 0 | 0 |
| 🟢 `AppendDoc/medium`, reused buffer | 544.5 | 3.9 GB/s | 0 | 0 |
| 🟢 `AppendDoc/large`, reused buffer | 27 937 | 2.5 GB/s | 0 | 0 |
| 🟢 `AppendDoc/flat`, reused buffer | 22.0 | 52 GB/s | 0 | 0 |
| 🟢 `Docf/heredoc`, two arguments | 76.3 | | 56 | 2 |
| ⚪ `Docf/MakeNowJust` | 92.4 | | 104 | 3 |
| 🟢 `DocParallel` (15 goroutines) | 26.8 | 3.5 GB/s | 96 | 1 |

### 📐 `Margin` against a split-and-join `trimMargin` — `BenchmarkMargin`

The comparison is the plain implementation the fuzz target checks `Margin`
against: `strings.Split`, trim, `strings.Join`.

| Input | `heredoc.Margin` | split-join | Speed-up | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: |
| 🟢 `small`, 3 lines | 49.0 ns | 110.8 ns | **2.26×** | **64** vs 224 | **1** vs 3 |
| 🟢 `large`, 2 000 lines | 35.3 µs | 53.3 µs | **1.51×** | **122 881** vs 188 417 | **1** vs 3 |
| 🟢 `no-margin`, 20 lines | 151.7 ns | 593.8 ns | **3.91×** | **0** vs 1 856 | **0** vs 3 |

### 🔹 Package `dot` — `BenchmarkShortNames`

| Short name | ns/op | Same as | ns/op |
| --- | ---: | --- | ---: |
| `D` | 48.5 | `heredoc.Doc` | 48.3 |
| `M` | 33.6 | `heredoc.Margin` | 33.1 |
| `Df` | 75.7 | | |
| `Mf` | 55.1 | | |

The short names are inlined: they cost what the functions they name cost.

### 🧪 Example: rendering an HTTP response — `examples/append-buffer`

| Benchmark | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| 🟢 `RenderStatus`: `AppendDoc` into a pooled buffer | 36.9 | 0 | 0 |
| 🟠 `RenderStatusString`: `Doc` + string concatenation | 89.3 | 464 | 2 |

## 🔍 Reading the numbers

```mermaid
xychart-beta
    title "ns/op, lower is better: bars MakeNowJust/heredoc/v2, line heredoc"
    x-axis ["small", "first-line", "flat", "medium"]
    y-axis "ns/op" 0 --> 1100
    bar [91.4, 55.1, 390.9, 1056]
    line [58.9, 37.6, 10.5, 684]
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
  size, so it allocates 28–50% fewer bytes, and the memory a long-lived
  result keeps is exactly its length.
- **Nothing to remove costs nothing.** When a line with content has no
  indentation, the scan stops there and `Doc` returns a substring of its
  input: `flat` is 37× faster, with no allocation.
- **Fewer passes for typical documents.** Finding newlines is most of the
  work. The scan remembers where the first 64 lines end, so `render` does not
  search for them again: up to 64 lines, `Doc` is about 1.5× faster.
- **Long documents** (beyond 64 lines) search for line ends twice, as the
  reference effectively does; the single exact allocation still makes them
  faster and about 30% lighter. Both grow linearly.
- **Indentation of 32 or more** costs one more pass over blank lines to size
  the result exactly; it is still faster than the reference.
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
# everything: the library, package dot and the examples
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
