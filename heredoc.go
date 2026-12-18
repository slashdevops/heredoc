package heredoc

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"unsafe"
)

// noIndent is the indentation of a body that has no line with content. It is
// larger than any line, so no line is ever long enough to be trimmed by it.
const noIndent = int(^uint(0) >> 1)

// Doc returns raw as a here-document: the common indentation of its lines is
// removed, so a raw string literal can be indented with the code around it.
//
// The rules, identical to those of github.com/MakeNowJust/heredoc/v2:
//
//   - When raw starts with a newline, that newline is dropped. Otherwise the
//     first line is kept exactly as written and takes no part in the rest.
//   - The indentation of a line is its run of leading spaces (U+0020) and
//     tabs (U+0009), each counting as one. Other characters, such as U+3000
//     or a carriage return, are content.
//   - The indentation removed from every line is the smallest indentation
//     of the lines that hold content. Lines made only of spaces and tabs do
//     not count towards it.
//   - A line holding only spaces and tabs loses that many bytes when it is
//     long enough, and is kept unchanged when it is shorter. The last line
//     is the exception: when it is shorter, it becomes empty, so the
//     indentation of a closing backquote never reaches the result.
//
// Doc allocates nothing when the result is a substring of raw, such as when
// no line is indented, and makes one allocation of exactly the result's size
// otherwise. It is safe for concurrent use.
func Doc(raw string) string {
	var ends lineEnds
	l := scan(raw, &ends)
	if l.size < 0 {
		return l.text
	}

	buf := make([]byte, l.size)
	l.render(buf, &ends)

	// buf is never written again and nothing else refers to it, so the
	// string can share its memory, as strings.Builder does.
	return unsafe.String(unsafe.SliceData(buf), len(buf))
}

// Docf returns the here-document of raw, as [Doc] does, formatted with args
// as [fmt.Sprintf] formats them.
func Docf(raw string, args ...any) string {
	return fmt.Sprintf(Doc(raw), args...)
}

// AppendDoc appends the here-document of raw, as [Doc] returns it, to dst and
// returns the extended slice. It grows dst at most once, and not at all when
// dst has the capacity, so a reused buffer makes it free of allocations.
func AppendDoc(dst []byte, raw string) []byte {
	var ends lineEnds
	l := scan(raw, &ends)
	if l.size < 0 {
		return append(dst, l.text...)
	}

	n := len(dst)
	dst = slices.Grow(dst, l.size)[:n+l.size]
	l.render(dst[n:], &ends)

	return dst
}

// layout is how raw becomes its here-document: either text, a substring of
// raw that is the result, or head followed by the lines of body with indent
// bytes removed from each, size bytes in all.
type layout struct {
	text   string // the result, when size < 0
	head   string // kept as it is: the first line and its newline, or ""
	body   string // the lines to dedent
	indent int    // the bytes to remove from each line of body
	size   int    // the length of the result, or -1 when it is text
}

// lineEnds holds where the first lines of a body end, as scan finds them, so
// render does not search for them again. It lives on the caller's stack.
type lineEnds struct {
	n   int             // how many ends are recorded
	end [maxEnds]uint32 // the offsets in body of the first n newlines
}

// maxEnds is how many line ends a lineEnds holds: most documents have fewer
// lines, and the lines of longer ones are found again by render.
const maxEnds = 64

// blankBuckets is how many lengths of blank lines scan counts one by one;
// longer blank lines share the last bucket.
const blankBuckets = 32

// scan reads raw once and returns its layout: the indentation to remove and
// the exact size of the result, or the result itself when it is a substring
// of raw.
func scan(raw string, ends *lineEnds) layout {
	if raw == "" {
		return layout{size: -1}
	}

	var head, body string
	if raw[0] == '\n' {
		body = raw[1:]
	} else {
		i := strings.IndexByte(raw, '\n')
		if i < 0 {
			return layout{text: raw, size: -1}
		}

		head, body = raw[:i+1], raw[i+1:]
	}

	// The result's size depends on the smallest indentation, which is known
	// only at the end. Every line with content loses it; a blank line loses
	// it only when it is that long, so blank lines are counted by length.
	var (
		indent  = noIndent
		content int                   // lines with content
		blanks  [blankBuckets + 1]int // blank lines but the last, by length
		last    string
	)

	record := uint64(len(body)) <= math.MaxUint32
	for rest := body; ; {
		line := rest
		i := strings.IndexByte(rest, '\n')
		if i >= 0 {
			line, rest = rest[:i], rest[i+1:]
			if record && ends.n < maxEnds {
				ends.end[ends.n] = uint32(len(body) - len(rest) - 1)
				ends.n++
			}
		}

		n := 0
		for n < len(line) && (line[n] == ' ' || line[n] == '\t') {
			n++
		}

		switch {
		case n < len(line):
			// line[n] is content.
			if n == 0 {
				// Nothing is removed from any line.
				return layout{text: raw[len(raw)-len(head)-len(body):], size: -1}
			}

			content++
			indent = min(indent, n)
		case i >= 0:
			blanks[min(n, blankBuckets)]++
		}

		if i < 0 {
			last = line
			break
		}
	}

	if indent == noIndent {
		// No line has content: every line but the last is kept, and the
		// last, made of spaces and tabs only, is dropped.
		return layout{text: raw[len(raw)-len(head)-len(body) : len(raw)-len(last)], size: -1}
	}

	removed := content * indent
	switch {
	case indent >= blankBuckets:
		// Blank lines this long were not counted one by one: measure them.
		for rest := body; ; {
			i := strings.IndexByte(rest, '\n')
			if i < 0 {
				break
			}

			if i >= indent && isBlank(rest[:i]) {
				removed += indent
			}

			rest = rest[i+1:]
		}
	default:
		for _, c := range blanks[indent:] {
			removed += c * indent
		}
	}

	if isBlank(last) {
		// Dropped when shorter than indent, trimmed otherwise.
		removed += min(len(last), indent)
	}

	return layout{head: head, body: body, indent: indent, size: len(head) + len(body) - removed}
}

// render writes the result into dst, which is exactly l.size bytes long,
// using the line ends scan recorded.
func (l layout) render(dst []byte, ends *lineEnds) {
	w := copy(dst, l.head)
	body, indent := l.body, l.indent

	// The recorded lines, then the rest, found one by one.
	from := 0
	for _, e := range ends.end[:ends.n] {
		w += copyLine(dst[w:], body[from:int(e)+1], indent)
		from = int(e) + 1
	}

	body = body[from:]
	for {
		i := strings.IndexByte(body, '\n')
		if i < 0 {
			// The last line: when it is shorter than indent it holds only
			// spaces and tabs, and is dropped.
			if len(body) >= indent {
				copy(dst[w:], body[indent:])
			}

			return
		}

		w += copyLine(dst[w:], body[:i+1], indent)
		body = body[i+1:]
	}
}

// copyLine copies line, which ends with its newline, to dst without its first
// indent bytes, and returns how many bytes it copied. A line shorter than
// indent holds only spaces and tabs, and is copied whole.
func copyLine(dst []byte, line string, indent int) int {
	if len(line) > indent {
		line = line[indent:]
	}

	return copy(dst, line)
}
