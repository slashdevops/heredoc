---
name: 🐛 Bug report
about: Something does not work as documented
title: 'bug: '
labels: bug
assignees: ''

---

> ⚠️ If the bug makes the library panic, hang or use unbounded memory, report it privately through
> [Security advisories](https://github.com/slashdevops/heredoc/security/advisories/new) instead.

**Describe the bug**
A clear and concise description of what the bug is.

**To reproduce**
A minimal Go program or test. Quote the input with `%q` so its spaces, tabs and newlines are visible:

```go
fmt.Printf("%q\n", heredoc.Doc("..."))
```

**Expected behaviour**
What you expected, also quoted with `%q`. If it differs from what `github.com/MakeNowJust/heredoc/v2` returns, say so: `Doc` returns what that package returns, by design.

**Environment**
- `heredoc` version:
- Go version (`go version`):
- OS/arch:

**Additional context**
Anything else that helps.
