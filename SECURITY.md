# 🔒 Security Policy

`heredoc` processes strings that a program usually writes itself, but a
library must not panic, hang or exhaust memory on any input.

[![CodeQL Advanced](https://github.com/slashdevops/heredoc/actions/workflows/codeql.yml/badge.svg)](https://github.com/slashdevops/heredoc/actions/workflows/codeql.yml)

## 📦 Supported versions

Security fixes go to the latest release only. Upgrade with
`go get -u github.com/slashdevops/heredoc@latest`.

| Version | Supported |
| ------- | --------- |
| latest release | ✅ |
| older   | ❌ |

## 🎯 What counts as a vulnerability

**Report privately** anything where an input makes the library:

| | Example |
| --- | --- |
| 🚨 | panic, or read or write out of bounds |
| 🚨 | not return, or take time that is not linear in the input's length |
| 🚨 | allocate memory that is not proportional to the input's length |
| 🚨 | return memory that a later call changes (a result is immutable) |
| 🚨 | race with another call (every function is documented as safe for concurrent use) |

**Not vulnerabilities**, report them as ordinary issues:

| | Example |
| --- | --- |
| ℹ️ | `Doc` returns something you did not expect but that `github.com/MakeNowJust/heredoc/v2` also returns: that is the documented behaviour |
| ℹ️ | A difference from another language's here-documents |

## 📣 Reporting a vulnerability

1. **Do not open a public issue, discussion or pull request.**
2. Report it through
   [GitHub private vulnerability reporting](https://github.com/slashdevops/heredoc/security/advisories/new).
3. Include the library version, `go version`, and a minimal program or test
   that reproduces it, with the input quoted with `%q`.

### ⏱️ What happens next

```mermaid
sequenceDiagram
    autonumber
    participant R as 🧑‍💻 Reporter
    participant M as 🛡️ Maintainer
    participant G as 🐙 GitHub advisory
    R->>G: private report
    G->>M: notification
    M->>R: acknowledgement (target: 3 business days)
    M->>M: reproduce and assess severity (target: 10 business days)
    M->>G: fix in a temporary private fork
    M->>G: release a patched version
    M->>G: publish the advisory, reporter credited
    G-->>R: published
```

- We keep you informed at each step and agree the disclosure date with you.
- Reporters are credited in the advisory unless they ask not to be.
- The targets above are what we aim for; a complex issue can take longer, and
  we will tell you if it does.

## 🛡️ How the project protects itself

- **No dependencies**: standard library only, tests included.
- **CodeQL** on every push, pull request and weekly; **Dependabot** for
  GitHub Actions.
- **Race-checked tests** on Linux, macOS and Windows, a **32-bit** test run,
  and **fuzz targets** (`FuzzDoc`, `FuzzMarginPrefix`) on every pull request.
- A **95% coverage gate** (the code is at 100%).
- **DCO** sign-off on every commit ([DCO.md](DCO.md)).
