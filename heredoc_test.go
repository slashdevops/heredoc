package heredoc

import (
	"math/rand/v2"
	"strings"
	"testing"
	"unicode/utf8"
	"unsafe"
)

// docTests pins every rule of Doc, and with it every behaviour of
// github.com/MakeNowJust/heredoc/v2 that a rewrite could change. The first
// block is that package's own test table.
var docTests = []struct {
	name string
	raw  string
	want string
}{
	// github.com/MakeNowJust/heredoc/v2's test table.
	{"empty", "", ""},
	{"leading newline, trailing indented newline", "\n\t\tFoo\n\t\tBar\n\t\t", "Foo\nBar\n"},
	{"first line kept", "Foo\n\t\tBar", "Foo\nBar"},
	{"blank line longer than indent keeps the excess", "Foo\n\t\t\t\n\t\tBar\n\t\t", "Foo\n\t\nBar\n"},
	{"nested indentation", "\n\t\tFoo\n\t\t\tBar\n\t\t\t\tHoge\n\t\t\t\t\t", "Foo\n\tBar\n\t\tHoge\n\t\t\t"},
	{"single line", "Foo Bar", "Foo Bar"},
	{"closing line less indented", "\n\t\tFoo\n\t\tBar\n\t", "Foo\nBar\n"},
	{"ideographic space is content", "\n　zenkaku space", "　zenkaku space"},

	// The first line.
	{"only a newline", "\n", ""},
	{"two newlines", "\n\n", "\n"},
	{"first line indented and kept", "  a\n  b", "  a\nb"},
	{"first line not measured", "a\n    b\n      c", "a\nb\n  c"},
	{"first line blank and kept", "   \n  a\n  b", "   \na\nb"},
	{"single line with spaces", "   ", "   "},
	{"single line ending in newline", "Foo\n", "Foo\n"},
	{"first line then blank last line", "Foo\n  ", "Foo\n"},
	{"only the leading newline is dropped", "\n\n  a", "\na"},

	// What counts as indentation.
	{"spaces", "\n    a\n  b", "  a\nb"},
	{"tabs and spaces count one each", "\n\t  a\n    b", "a\n b"},
	{"carriage return is content", "\n  a\r\n  \r\n  b", "a\r\n\r\nb"},
	{"carriage return line disables dedent", "\n  a\n\r\n  b", "  a\n\r\n  b"},
	{"no-break space is content", "\n   a\n   b", " a\n b"},
	{"invalid UTF-8 is content", "\n  \xff\n   b", "\xff\n b"},
	{"line with no indentation", "\n    a\nb\n    c", "    a\nb\n    c"},

	// Blank lines.
	{"blank line shorter than indent kept", "\n    a\n  \n    b", "a\n  \nb"},
	{"empty line kept", "\n    a\n\n    b", "a\n\nb"},
	{"blank line as long as indent emptied", "\n    a\n    \n    b", "a\n\nb"},
	{"blank lines do not set the indent", "\n    a\n \n\t\n    b\n", "a\n \n\t\nb\n"},

	// The last line.
	{"last blank line shorter dropped", "\n    a\n  ", "a\n"},
	{"last blank line as long emptied", "\n    a\n    ", "a\n"},
	{"last blank line longer keeps the excess", "\n    a\n      ", "a\n  "},
	{"last line empty", "\n    a\n", "a\n"},
	{"last line with content", "\n    a\n    b", "a\nb"},

	// No line with content.
	{"only blank lines", "\n   \n  ", "   \n"},
	{"only blank lines, longer last", "\n  \n   ", "  \n"},
	{"only empty lines", "\n\n\n", "\n\n"},
	{"first line kept, rest blank", "Foo\n   \n  ", "Foo\n   \n"},

	// Indentation past the blank line buckets.
	{"deep indentation with blank lines", "\n" + strings.Repeat(" ", 40) + "a\n" + strings.Repeat(" ", 45) + "\n" + strings.Repeat(" ", 10) + "\n" + strings.Repeat(" ", 40) + "b\n" + strings.Repeat(" ", 38), "a\n     \n" + strings.Repeat(" ", 10) + "\nb\n"},
	{"deep indentation, longer last line", "\n" + strings.Repeat("\t", 33) + "a\n" + strings.Repeat("\t", 35), "a\n\t\t"},

	// The worked example of docs/how-it-works.md.
	{"worked example", "\n\t\tUsage:\n\n\t\t  -v\n\t", "Usage:\n\n  -v\n"},

	// Larger documents.
	{"usage text", `
		Usage: tool [flags]

		Flags:
		  -v  verbose
	`, "Usage: tool [flags]\n\nFlags:\n  -v  verbose\n"},
	{"sql", `
			SELECT id, name
			  FROM users
			 WHERE id = $1
		`, "SELECT id, name\n  FROM users\n WHERE id = $1\n"},
}

func TestDoc(t *testing.T) {
	t.Parallel()

	for _, tt := range docTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := Doc(tt.raw); got != tt.want {
				t.Errorf("Doc(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

// TestDocMatchesReference checks the table against the implementation of
// github.com/MakeNowJust/heredoc/v2, so a wrong expectation cannot hide a
// difference from it.
func TestDocMatchesReference(t *testing.T) {
	t.Parallel()

	for _, tt := range docTests {
		if want := referenceDoc(tt.raw); tt.want != want {
			t.Errorf("%s: the table expects %q, github.com/MakeNowJust/heredoc/v2 returns %q", tt.name, tt.want, want)
		}
	}
}

func TestAppendDoc(t *testing.T) {
	t.Parallel()

	for _, tt := range docTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			for _, prefix := range []string{"", "prefix:"} {
				got := AppendDoc([]byte(prefix), tt.raw)
				if want := prefix + tt.want; string(got) != want {
					t.Errorf("AppendDoc(%q, %q) = %q, want %q", prefix, tt.raw, got, want)
				}
			}
		})
	}
}

func TestDocf(t *testing.T) {
	t.Parallel()

	got := Docf(`
		int: %3d
		string: %s
	`, 42, "Hello")
	if want := "int:  42\nstring: Hello\n"; got != want {
		t.Errorf("Docf() = %q, want %q", got, want)
	}
}

// TestDocSizesExactly checks that the result of Doc is allocated at exactly
// its size: a larger allocation would be memory held for as long as the
// result lives.
func TestDocSizesExactly(t *testing.T) {
	t.Parallel()

	for _, tt := range docTests {
		if l := scan(tt.raw, new(lineEnds)); l.size >= 0 && l.size != len(tt.want) {
			t.Errorf("%s: size = %d, want %d", tt.name, l.size, len(tt.want))
		}
	}
}

func TestDocAllocations(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want float64
	}{
		{"single line", "Foo Bar", 0},
		{"no indentation", "\nFoo\nBar\n", 0},
		{"first line kept, no indentation", "Foo\nBar\n", 0},
		{"only blank lines", "\n  \n  ", 0},
		{"indented", "\n\t\tFoo\n\t\tBar\n\t", 1},
	}

	for _, tt := range tests {
		if got := testing.AllocsPerRun(100, func() { _ = Doc(tt.raw) }); got != tt.want {
			t.Errorf("%s: Doc allocates %v times, want %v", tt.name, got, tt.want)
		}
	}
}

func TestAppendDocDoesNotAllocateWithCapacity(t *testing.T) {
	raw := "\n\t\tFoo\n\t\tBar\n\t"
	buf := make([]byte, 0, 64)

	if got := testing.AllocsPerRun(100, func() { buf = AppendDoc(buf[:0], raw) }); got != 0 {
		t.Errorf("AppendDoc into a buffer with capacity allocates %v times, want 0", got)
	}
}

// TestDocResultSharesInput checks the fast paths: a result that is part of
// the input is the input's memory, not a copy.
func TestDocResultSharesInput(t *testing.T) {
	t.Parallel()

	raw := "\nFoo\nBar\n"
	if got := Doc(raw); unsafe.StringData(got) != unsafe.StringData(raw[1:]) {
		t.Errorf("Doc(%q) copied its input", raw)
	}

	raw = "Foo\nBar\n  "
	if got := Doc(raw); unsafe.StringData(got) != unsafe.StringData(raw) {
		t.Errorf("Doc(%q) copied its input", raw)
	}
}

func TestDocLargeInput(t *testing.T) {
	t.Parallel()

	var b strings.Builder
	b.WriteString("\n")
	for range 10_000 {
		b.WriteString("\t\tline of text\n\t\t\tnested\n\n")
	}
	b.WriteString("\t")
	raw := b.String()

	if got, want := Doc(raw), referenceDoc(raw); got != want {
		t.Fatalf("Doc of a large input differs from github.com/MakeNowJust/heredoc/v2 (len %d, want %d)", len(got), len(want))
	}
}

// TestDocRandomMatchesReference compares Doc with the implementation of
// github.com/MakeNowJust/heredoc/v2 on documents the fuzz target seldom
// builds: many lines, deep indentation, and blank lines of every length.
func TestDocRandomMatchesReference(t *testing.T) {
	t.Parallel()

	r := rand.New(rand.NewPCG(1, 2))
	pieces := []string{" ", "\t", "a", "\r", "\u3000"}

	for range 5_000 {
		var b strings.Builder
		if r.IntN(2) == 0 {
			b.WriteByte('\n')
		}

		lines := r.IntN(150)
		base := r.IntN(48)
		for l := range lines {
			if l > 0 {
				b.WriteByte('\n')
			}

			for range base + r.IntN(4) - r.IntN(2) {
				b.WriteString(pieces[r.IntN(2)])
			}

			// One line in four is blank.
			if r.IntN(4) > 0 {
				for range r.IntN(12) {
					b.WriteString(pieces[r.IntN(len(pieces))])
				}
				b.WriteString("x")
			}
		}

		raw := b.String()
		if got, want := Doc(raw), referenceDoc(raw); got != want {
			t.Fatalf("Doc(%q) = %q, github.com/MakeNowJust/heredoc/v2 returns %q", raw, got, want)
		}
	}
}

// FuzzDoc checks that Doc, AppendDoc and Docf agree with the implementation of
// github.com/MakeNowJust/heredoc/v2 for every input.
func FuzzDoc(f *testing.F) {
	for _, tt := range docTests {
		f.Add(tt.raw)
	}
	f.Add("\n \t \n\t \n \t")
	f.Add("x\n\r\n \r")

	f.Fuzz(func(t *testing.T, raw string) {
		want := referenceDoc(raw)

		if got := Doc(raw); got != want {
			t.Fatalf("Doc(%q) = %q, github.com/MakeNowJust/heredoc/v2 returns %q", raw, got, want)
		}

		if got := AppendDoc([]byte("p"), raw); string(got) != "p"+want {
			t.Fatalf("AppendDoc(\"p\", %q) = %q, want %q", raw, got, "p"+want)
		}

		// Doc removes only spaces and tabs, so it never breaks a valid
		// UTF-8 sequence.
		if utf8.ValidString(raw) && !utf8.ValidString(want) {
			t.Fatalf("Doc(%q) = %q, invalid UTF-8", raw, want)
		}
	})
}
