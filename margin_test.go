package heredoc

import (
	"strings"
	"testing"
	"unsafe"
)

// referenceMargin is Kotlin's String.trimMargin written as plainly as
// possible, with spaces and tabs as its whitespace and '\n' as its line
// break: the oracle the fuzz target compares MarginPrefix against.
func referenceMargin(raw, prefix string) string {
	lines := strings.Split(raw, "\n")
	blank := func(s string) bool { return strings.Trim(s, " \t") == "" }

	out := make([]string, 0, len(lines))
	for i, line := range lines {
		if (i == 0 || i == len(lines)-1) && blank(line) {
			continue
		}

		rest := strings.TrimLeft(line, " \t")
		if after, ok := strings.CutPrefix(rest, prefix); ok {
			line = after
		}

		out = append(out, line)
	}

	return strings.Join(out, "\n")
}

var marginTests = []struct {
	name   string
	raw    string
	prefix string
	want   string
}{
	{"empty", "", "|", ""},
	{"single blank line", "   ", "|", ""},
	{"only a newline", "\n", "|", ""},
	{"single line with margin", "  |a", "|", "a"},
	{"single line without margin", "a", "|", "a"},
	{"blank ends dropped", "\n\t\t|a\n\t\t|b\n\t", "|", "a\nb"},
	{"indentation after the margin kept", "\n  |  a\n  |    b\n", "|", "  a\n    b"},
	{"trailing spaces kept", "\n  |a   \n", "|", "a   "},
	{"line without margin kept", "\n  |a\n  b\n  |c\n", "|", "a\n  b\nc"},
	{"inner blank line kept", "\n  |a\n   \n  |b\n", "|", "a\n   \nb"},
	{"empty margin line", "\n  |\n  |a\n", "|", "\na"},
	{"first line with content kept", "  |a\n  |b", "|", "a\nb"},
	{"last line with content kept", "\n  |a\n  |b", "|", "a\nb"},
	{"only the first prefix removed", "\n  || a |\n", "|", "| a |"},
	{"prefix inside the line is content", "\n  a | b\n", "|", "  a | b"},
	{"two blank lines", "  \n  ", "|", ""},
	{"three blank lines keep the middle", "  \n \n  ", "|", " "},
	{"longer prefix", "\n  >>> a\n  >>>b\n", ">>>", " a\nb"},
	{"partial prefix is content", "\n  >> a\n", ">>>", "  >> a"},
	{"empty prefix trims leading blanks", "\n   a\n\t b\n", "", "a\nb"},
	{"carriage return is content", "\n  |a\r\n  |b\r\n", "|", "a\r\nb\r"},
	{"ideographic space is not a blank", "\n　|a\n", "|", "　|a"},
	{"no margin anywhere", "\na\nb\n", "|", "a\nb"},
}

func TestMarginPrefix(t *testing.T) {
	t.Parallel()

	for _, tt := range marginTests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := MarginPrefix(tt.raw, tt.prefix); got != tt.want {
				t.Errorf("MarginPrefix(%q, %q) = %q, want %q", tt.raw, tt.prefix, got, tt.want)
			}

			if want := referenceMargin(tt.raw, tt.prefix); tt.want != want {
				t.Errorf("the table expects %q, the reference returns %q", tt.want, want)
			}
		})
	}
}

func TestMargin(t *testing.T) {
	t.Parallel()

	got := Margin(`
		|  SELECT id
		|    FROM users
		|   WHERE id = $1
	`)
	if want := "  SELECT id\n    FROM users\n   WHERE id = $1"; got != want {
		t.Errorf("Margin() = %q, want %q", got, want)
	}
}

func TestMarginf(t *testing.T) {
	t.Parallel()

	got := Marginf(`
		|name: %s
		|  id: %d
	`, "gopher", 7)
	if want := "name: gopher\n  id: 7"; got != want {
		t.Errorf("Marginf() = %q, want %q", got, want)
	}
}

func TestMarginAllocations(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want float64
	}{
		{"no margin", "\na\nb\n", 0},
		{"margin", "\n  |a\n  |b\n", 1},
	}

	for _, tt := range tests {
		if got := testing.AllocsPerRun(100, func() { _ = Margin(tt.raw) }); got != tt.want {
			t.Errorf("%s: Margin allocates %v times, want %v", tt.name, got, tt.want)
		}
	}
}

func TestMarginResultSharesInput(t *testing.T) {
	t.Parallel()

	raw := "\na\nb\n"
	if got := Margin(raw); unsafe.StringData(got) != unsafe.StringData(raw[1:]) {
		t.Errorf("Margin(%q) copied its input", raw)
	}
}

func FuzzMarginPrefix(f *testing.F) {
	for _, tt := range marginTests {
		f.Add(tt.raw, tt.prefix)
	}

	f.Fuzz(func(t *testing.T, raw, prefix string) {
		if got, want := MarginPrefix(raw, prefix), referenceMargin(raw, prefix); got != want {
			t.Fatalf("MarginPrefix(%q, %q) = %q, the reference returns %q", raw, prefix, got, want)
		}
	})
}
