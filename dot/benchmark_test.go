package dot_test

import (
	"testing"

	"github.com/slashdevops/heredoc"
	. "github.com/slashdevops/heredoc/dot"
)

// The short names are one call away from package heredoc: the compiler
// inlines them, so they cost what the functions they name cost.
func BenchmarkShortNames(b *testing.B) {
	raw := "\n\t\tUsage: tool [flags]\n\n\t\tFlags:\n\t\t  -v  verbose\n\t"
	margin := "\n\t\t|  SELECT id\n\t\t|    FROM users\n\t"

	benchmarks := []struct {
		name string
		fn   func()
	}{
		{"D", func() { _ = D(raw) }},
		{"heredoc.Doc", func() { _ = heredoc.Doc(raw) }},
		{"Df", func() { _ = Df(raw) }},
		{"M", func() { _ = M(margin) }},
		{"heredoc.Margin", func() { _ = heredoc.Margin(margin) }},
		{"Mf", func() { _ = Mf(margin) }},
	}

	for _, bm := range benchmarks {
		b.Run(bm.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				bm.fn()
			}
		})
	}
}
