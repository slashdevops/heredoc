package heredoc

import (
	"strings"
	"testing"
)

// The inputs of the benchmarks: what a program passes to Doc, from a short
// message to a large generated document.
var benchInputs = []struct {
	name string
	raw  string
}{
	{"small", `
		Usage: tool [flags] <file>

		Flags:
		  -o string  output file
		  -v         verbose
	`},
	{"medium", "\n" + strings.Repeat("\t\tLorem ipsum dolor sit amet, consectetur adipiscing elit,\n\t\t\tsed do eiusmod tempor incididunt ut labore.\n\n", 20) + "\t"},
	{"large", "\n" + strings.Repeat("\t\tLorem ipsum dolor sit amet, consectetur adipiscing elit,\n\t\t\tsed do eiusmod tempor incididunt ut labore.\n\n", 640) + "\t"},
	{"flat", "\n" + strings.Repeat("Lorem ipsum dolor sit amet, consectetur adipiscing elit,\n", 20)},
	{"first-line", "Lorem ipsum dolor sit amet,\n\t\tconsectetur adipiscing elit,\n\t\tsed do eiusmod tempor.\n\t"},
}

// BenchmarkDoc compares Doc with github.com/MakeNowJust/heredoc/v2 on the
// same inputs.
func BenchmarkDoc(b *testing.B) {
	for _, in := range benchInputs {
		b.Run(in.name+"/heredoc", func(b *testing.B) {
			b.SetBytes(int64(len(in.raw)))
			b.ReportAllocs()
			for b.Loop() {
				_ = Doc(in.raw)
			}
		})

		b.Run(in.name+"/MakeNowJust", func(b *testing.B) {
			b.SetBytes(int64(len(in.raw)))
			b.ReportAllocs()
			for b.Loop() {
				_ = referenceDoc(in.raw)
			}
		})
	}
}

func BenchmarkAppendDoc(b *testing.B) {
	for _, in := range benchInputs {
		b.Run(in.name, func(b *testing.B) {
			buf := make([]byte, 0, len(in.raw))
			b.SetBytes(int64(len(in.raw)))
			b.ReportAllocs()
			for b.Loop() {
				buf = AppendDoc(buf[:0], in.raw)
			}
		})
	}
}

func BenchmarkDocf(b *testing.B) {
	raw := `
		GOOS:   %s
		Answer: %d
	`

	b.Run("heredoc", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			_ = Docf(raw, "linux", 42)
		}
	})
}

func BenchmarkMargin(b *testing.B) {
	inputs := []struct {
		name string
		raw  string
	}{
		{"small", `
			|  SELECT id, name
			|    FROM users
			|   WHERE id = $1
		`},
		{"large", "\n" + strings.Repeat("\t\t|  Lorem ipsum dolor sit amet, consectetur adipiscing elit,\n", 2000) + "\t"},
		{"no-margin", "\n" + strings.Repeat("Lorem ipsum dolor sit amet, consectetur adipiscing elit,\n", 20)},
	}

	for _, in := range inputs {
		b.Run(in.name, func(b *testing.B) {
			b.SetBytes(int64(len(in.raw)))
			b.ReportAllocs()
			for b.Loop() {
				_ = Margin(in.raw)
			}
		})
	}
}

// BenchmarkDocParallel shows that Doc shares nothing between calls.
func BenchmarkDocParallel(b *testing.B) {
	raw := benchInputs[0].raw
	b.SetBytes(int64(len(raw)))
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = Doc(raw)
		}
	})
}
