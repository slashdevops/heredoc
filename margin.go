package heredoc

import (
	"fmt"
	"strings"
)

// DefaultMarginPrefix is the margin prefix [Margin] uses.
const DefaultMarginPrefix = "|"

// Margin returns raw with a margin removed from every line, modelled on Kotlin's
// trimMargin. A line's margin is its leading spaces and tabs followed by
// [DefaultMarginPrefix], "|":
//
//	heredoc.Margin(`
//	    |  indented
//	    |trailing spaces kept:   `)
//
// returns "  indented\ntrailing spaces kept:   ".
//
// Where [Doc] infers the indentation to remove, Margin marks it, so a result
// may start every line with spaces, and an editor that re-indents the code
// cannot change it. The rules:
//
//   - A line whose first character after its leading spaces and tabs is not
//     the prefix is kept unchanged.
//   - The first and the last line are dropped when they hold only spaces and
//     tabs, so the newlines after the opening backquote and before the
//     closing one do not reach the result.
//
// Margin allocates nothing when the result is a substring of raw, and makes
// one allocation of exactly the result's size otherwise. It is safe for
// concurrent use.
func Margin(raw string) string {
	return MarginPrefix(raw, DefaultMarginPrefix)
}

// Marginf returns raw with its margin removed, as [Margin] does, formatted
// with args as [fmt.Sprintf] formats them.
func Marginf(raw string, args ...any) string {
	return fmt.Sprintf(Margin(raw), args...)
}

// MarginPrefix returns raw with a margin removed from every line, as [Margin]
// does, with prefix in place of "|". An empty prefix removes the leading
// spaces and tabs of every line.
func MarginPrefix(raw, prefix string) string {
	raw = trimBlankEnds(raw)

	// Count the bytes the margins take, to size the result exactly or to
	// return raw itself when no line has a margin.
	cut := 0
	for rest := raw; ; {
		line, next, more := strings.Cut(rest, "\n")
		cut += margin(line, prefix)
		if !more {
			break
		}

		rest = next
	}

	if cut == 0 {
		return raw
	}

	var b strings.Builder
	b.Grow(len(raw) - cut)
	for rest := raw; ; {
		line, next, more := strings.Cut(rest, "\n")
		if !more {
			b.WriteString(line[margin(line, prefix):])

			return b.String()
		}

		// Line and newline in one call: rest still holds the newline.
		b.WriteString(rest[margin(line, prefix) : len(line)+1])
		rest = next
	}
}

// margin returns the length of line's margin: its leading spaces and tabs and
// the prefix after them, or 0 when the prefix does not follow them.
func margin(line, prefix string) int {
	n := 0
	for n < len(line) && (line[n] == ' ' || line[n] == '\t') {
		n++
	}

	if strings.HasPrefix(line[n:], prefix) {
		return n + len(prefix)
	}

	return 0
}

// trimBlankEnds drops the first line of s and its newline when the line holds
// only spaces and tabs, and the last line and the newline before it on the
// same condition. A blank s that is a single line becomes empty.
func trimBlankEnds(s string) string {
	if i := strings.IndexByte(s, '\n'); i < 0 {
		if isBlank(s) {
			return ""
		}

		return s
	} else if isBlank(s[:i]) {
		s = s[i+1:]
	}

	// After the first line is dropped, what remains may be the last line.
	if i := strings.LastIndexByte(s, '\n'); i < 0 {
		if isBlank(s) {
			return ""
		}
	} else if isBlank(s[i+1:]) {
		s = s[:i]
	}

	return s
}

// isBlank reports whether s holds only spaces and tabs.
func isBlank(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' && s[i] != '\t' {
			return false
		}
	}

	return true
}
