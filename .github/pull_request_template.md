## 📝 What and why

<!-- What this changes, and the problem it solves. Link the issue. -->

## 🧪 Tests

<!-- The test that failed before this change, and the output. -->

## ⚡ Benchmarks

<!-- For a change to Doc, AppendDoc or Margin: benchstat of before and after. -->

## ✅ Checklist

- [ ] Every commit is signed off (`git commit -s`, see [DCO.md](../DCO.md))
- [ ] `go test -race ./...` passes, and coverage stays at or above 95%
- [ ] `golangci-lint run ./...` reports no issues
- [ ] `Doc` still returns what `github.com/MakeNowJust/heredoc/v2` returns: `FuzzDoc` ran for at least a minute
- [ ] The benchmarks did not regress, and no new allocation appeared
- [ ] No new dependency: the module uses the standard library only
- [ ] Docs and examples are updated
